param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Path
)
$ErrorActionPreference = 'Stop'
if ($env:GLOBAL_CLOCK_SKIP_SIGN -eq '1') {
    Write-Host "Skipping Windows code signing (GLOBAL_CLOCK_SKIP_SIGN=1)"
    exit 0
}
if (-not (Test-Path -LiteralPath $Path)) {
    throw "sign-windows: file not found: $Path"
}
$pfx = $env:GLOBAL_CLOCK_CODESIGN_PFX
$secret = $env:GLOBAL_CLOCK_CODESIGN_PASSWORD
if (-not $pfx -or -not (Test-Path -LiteralPath $pfx)) {
    throw "sign-windows: set GLOBAL_CLOCK_CODESIGN_PFX to the code-signing .pfx (or set GLOBAL_CLOCK_SKIP_SIGN=1)"
}
if (-not $secret) {
    throw "sign-windows: set GLOBAL_CLOCK_CODESIGN_PASSWORD to the .pfx password"
}
$secure = ConvertTo-SecureString -String $secret -AsPlainText -Force
$cert = New-Object System.Security.Cryptography.X509Certificates.X509Certificate2($pfx, $secure)
$result = Set-AuthenticodeSignature -FilePath $Path -Certificate $cert -HashAlgorithm SHA256 -IncludeChain NotRoot
if ($result.Status -eq 'Valid' -or $result.Status -eq 'UnknownError') {
    Write-Host "Signed $Path (certificate $($cert.Thumbprint), status $($result.Status))"
    exit 0
}
throw "sign-windows: signing failed for $Path`: $($result.StatusMessage) ($($result.Status))"
