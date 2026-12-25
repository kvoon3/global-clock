param(
    [int]$Shards = 4,
    [double]$DefaultWeight = 0.16,
    [string]$Timeout = '20m',
    [switch]$Race,
    [switch]$Short,
    [switch]$SkipExtraPackages
)
$ErrorActionPreference = 'Stop'
$weights = @{
    'TestFaceStyleGridsChangeColumnsKeepAspect' = 37.4
    'TestSettingsScriptInkStyles' = 35.5
    'TestPreviousHoverCardAnimatesDynamicBackground' = 33
    'TestSettingsScriptInkStylesChinese' = 32.1
    'TestSettingsDynamicWallpapersAndRotation' = 21.2
    'TestSettingsFaceInkPreviewUpdates' = 20.6
    'TestSettingsDynamicWallpapersChinese' = 15.9
    'TestSettingsFaceTabChinese' = 12
    'TestDynamicWallpaperFillsScriptGlyphs' = 8.4
    'TestBackgroundPlacementRowOnScriptFace' = 8.2
    'TestPreviousFacePreviewShowsTargetAndRestoresFaceDraftOnly' = 8.1
    'TestFacePreviewDynamicBackgroundAnimates' = 6.7
    'TestFacePreviewDynamicTextPlacement' = 5.7
    'TestSettingsSidebarCapsuleSlides' = 4.5
    'TestFaceTransitionAnimatesAndSettles' = 4.4
    'TestPreviousFaceDynamicPreviewAnimates' = 3.4
    'TestSettingsRenderAllTabsAtFixedHeight' = 2.8
    'TestSettingsTabsHideHandwritingOnOtherFaces' = 2.5
    'TestTimeFormatToggleWorksOnEveryFace' = 2.2
    'TestAboutPageDirectUpdateActions' = 2.1
    'TestSettingsTabTransition' = 2
    'TestSettingsHandwritingTabFaces' = 1.9
    'TestSettingsChineseTabs' = 1.8
    'TestDynamicTabSelectsAnimatedWallpaperDraft' = 1.8
    'TestCacheTabScrollStableAcrossDeleteAndEmptyStates' = 1.7
    'TestBackgroundChooseAndNoBackgroundTileFlow' = 1.6
    'TestAboutPageUpdateActionsChinese' = 1.6
    'TestLiveWallpaperShaderAspectRatios' = 1.5
    'TestSettingsFaceDraftSaveAndDesktopIsolation' = 1.4
    'TestSettingsGlobalChangesApplyImmediately' = 1.3
    'TestQuickToolbarLookChangeCommitsOpenDraft' = 1.3
    'TestLiveWallpaperShaderAnimationAndRichness' = 1.3
    'TestDynamicWallpaperShadersRenderDistinctFrames' = 1.3
    'TestPreviousFacePreviewRendersTargetDifferences' = 1.2
    'TestSettingsFaceFirstDefaultAndOrder' = 1.2
    'TestSettingsGeneralTab' = 1.2
    'TestFacePerFaceBackgroundPreview' = 1.2
    'TestAllFacesRenderAtExtremeSizes' = 1.2
    'TestSettingsFacePreviewRendersEveryFace' = 1.1
    'TestLiveWallpaperViewRendering' = 1.1
    'TestPreviousFaceControlOpensFromOtherTab' = 1
    'TestFlipRapidStressNoDroppedFrames' = 1
}
$racePatterns = @(
    'TestUpdater.*'
    'TestBackgroundUpdate.*'
    'TestTrayCheckItemShowsUpdate.*'
    'TestOnline.*'
    'TestLoadOnlineBackground.*'
    'TestClearGalleryCache.*'
    'TestBackgroundChoose.*'
    'TestBackgroundPickerCancel.*'
    'TestRotationChooseImage.*'
    'TestSettingsScriptColorEyedropper.*'
    'TestPixelUnitChangeRefetches.*'
    'TestPinTogglesStayOrdered.*'
    'TestCoalesceAppliesLatestInOrder.*'
)
$root = Split-Path -Parent $PSScriptRoot
$go = (Get-Command go).Source
$temp = if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { [IO.Path]::GetTempPath() }
$cleanup = @()
$exitCode = 0
Push-Location $root
try {
    $allNames = @(& $go test -list '^Test' . | Where-Object { $_ -match '^Test' } | Sort-Object -Unique)
    if ($LASTEXITCODE -ne 0) {
        throw "go test -list failed with exit code $LASTEXITCODE"
    }
    if ($allNames.Count -eq 0) {
        throw 'go test -list returned no tests'
    }
    $names = $allNames
    if ($Race) {
        $select = '^(' + ($racePatterns -join '|') + ')$'
        $names = @($allNames | Where-Object { $_ -match $select })
        if ($names.Count -eq 0) {
            throw 'race test selection matched no tests'
        }
    }
    $buckets = @(for ($i = 0; $i -lt $Shards; $i++) {
        [pscustomobject]@{ Index = $i; Weight = 0.0; Names = [System.Collections.Generic.List[string]]::new() }
    })
    $items = foreach ($name in $names) {
        $weight = if (-not $Race -and $weights.ContainsKey($name)) { [double]$weights[$name] } else { $DefaultWeight }
        [pscustomobject]@{ Name = $name; Weight = $weight }
    }
    foreach ($item in ($items | Sort-Object @{ Expression = 'Weight'; Descending = $true }, @{ Expression = 'Name'; Descending = $false })) {
        $target = $buckets | Sort-Object Weight, Index | Select-Object -First 1
        $target.Names.Add($item.Name)
        $target.Weight += $item.Weight
    }
    $assigned = ($buckets | ForEach-Object { $_.Names.Count } | Measure-Object -Sum).Sum
    if ($assigned -ne $names.Count) {
        throw "shard assignment mismatch: $assigned of $($names.Count)"
    }
    foreach ($bucket in $buckets) {
        Write-Host ("shard {0}: {1} tests, budget {2:n1}s" -f $bucket.Index, $bucket.Names.Count, $bucket.Weight)
    }
    if (-not $SkipExtraPackages) {
        & $go test -count=1 ./clock ./tools/nocomment
        if ($LASTEXITCODE -ne 0) {
            throw "extra package tests failed with exit code $LASTEXITCODE"
        }
    }
    $exe = Join-Path $temp "global-clock-test-$PID.exe"
    $cleanup += $exe
    $compile = @('test', '-c')
    if ($Race) {
        $compile += '-race'
    }
    $compile += @('-o', $exe, '.')
    & $go @compile
    if ($LASTEXITCODE -ne 0) {
        throw "go test -c failed with exit code $LASTEXITCODE"
    }
    $runs = @()
    foreach ($bucket in $buckets) {
        $pattern = '^(' + ($bucket.Names -join '|') + ')$'
        $out = Join-Path $temp "global-clock-shard-$PID-$($bucket.Index).out"
        $err = Join-Path $temp "global-clock-shard-$PID-$($bucket.Index).err"
        $cleanup += $out
        $cleanup += $err
        $binaryArgs = @("-test.run=$pattern", "-test.timeout=$Timeout")
        if ($Short) {
            $binaryArgs += '-test.short'
        }
        $watch = [System.Diagnostics.Stopwatch]::StartNew()
        $proc = Start-Process -FilePath $exe -ArgumentList $binaryArgs -NoNewWindow -PassThru -RedirectStandardOutput $out -RedirectStandardError $err
        $runs += [pscustomobject]@{ Bucket = $bucket; Process = $proc; Out = $out; Err = $err; Watch = $watch }
    }
    $failed = $false
    foreach ($run in $runs) {
        $run.Process.WaitForExit()
        $run.Watch.Stop()
        $code = $run.Process.ExitCode
        Write-Host ("shard {0}: {1} tests, exit {2}, {3:n1}s" -f $run.Bucket.Index, $run.Bucket.Names.Count, $code, $run.Watch.Elapsed.TotalSeconds)
        if ($code -ne 0) {
            $failed = $true
            Write-Host "--- shard $($run.Bucket.Index) output ---"
            if (Test-Path -LiteralPath $run.Out) {
                Get-Content -LiteralPath $run.Out | ForEach-Object { Write-Host $_ }
            }
            if ((Test-Path -LiteralPath $run.Err) -and (Get-Item -LiteralPath $run.Err).Length -gt 0) {
                Get-Content -LiteralPath $run.Err | ForEach-Object { Write-Host $_ }
            }
        }
    }
    if ($failed) {
        $exitCode = 1
    }
}
finally {
    Pop-Location
    foreach ($path in $cleanup) {
        Remove-Item -LiteralPath $path -Force -ErrorAction SilentlyContinue
    }
}
exit $exitCode
