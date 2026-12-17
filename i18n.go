package main

import (
	"fmt"
	"strings"
	"time"
)

type Lang string

const (
	langEN Lang = "en"
	langZH Lang = "zh-Hans"
)

func resolveLang(tag string) Lang {
	low := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"))
	if strings.HasPrefix(low, "zh") {
		return langZH
	}
	return langEN
}

func (l Lang) code() Lang {
	if l == langZH {
		return langZH
	}
	return langEN
}

func (l Lang) tr(key string) string {
	if m, ok := translations[l.code()]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	if s, ok := translations[langEN][key]; ok {
		return s
	}
	return key
}

func (l Lang) trf(key string, args ...any) string {
	return fmt.Sprintf(l.tr(key), args...)
}

var translations = map[Lang]map[string]string{
	langEN: {
		"choose_place":                              "Choose time zone",
		"choose_face":                               "Choose face",
		"check_updates":                             "Check for updates",
		"update_available_fmt":                      "Update available: %s",
		"unpin":                                     "Unpin",
		"pin":                                       "Pin on top",
		"close":                                     "Close",
		"face_classic":                              "Classic face",
		"face_handwritten":                          "Handwritten face",
		"face_flip":                                 "Flip clock",
		"face_script":                               "Handwritten text",
		"face_ios":                                  "iOS clock",
		"face_numerals_duo":                         "Numerals Duo",
		"face_numerals_mono":                        "Numerals Mono",
		"face_stripes":                              "Stripes",
		"face_typograph":                            "Typograph",
		"face_california":                           "California",
		"face_gmt":                                  "GMT",
		"face_contour":                              "Contour",
		"face_exactograph":                          "Exactograph",
		"pinned":                                    "Pinned",
		"all_places":                                "All places",
		"pin_place_fmt":                             "Pin %s",
		"unpin_place_fmt":                           "Unpin %s",
		"update_title":                              "Software Update",
		"update_eyebrow_fmt":                        "GLOBAL CLOCK  ·  VERSION %s",
		"update_checking_heading":                   "Checking for updates",
		"update_checking_message":                   "Looking for the latest release on GitHub…",
		"update_checking_detail":                    "This usually takes a moment.",
		"update_uptodate_heading":                   "You're up to date",
		"update_uptodate_message":                   "Global Clock %s is the latest version.",
		"update_no_release":                         "No published release was found on GitHub. Check again later.",
		"update_available_heading":                  "Update available",
		"update_available_message":                  "Version %s is available. You have %s.",
		"update_released_fmt":                       "Released %s",
		"update_no_notes":                           "No release notes were provided.",
		"update_downloading_heading":                "Downloading update",
		"update_downloading_message":                "Version %s is downloading. Keep Global Clock open while it finishes.",
		"update_download_canceled":                  "Download canceled. Install the update whenever you're ready.",
		"update_installed_heading":                  "Restart to update",
		"update_installed_message":                  "Global Clock %s is installed and ready.",
		"update_installed_detail":                   "Restart the app to use the new version.",
		"update_install_error_heading":              "Update didn't finish",
		"update_install_error_message":              "The update couldn't be installed. Please try again.",
		"update_install_error_detail":               "If it keeps happening, download the latest release from GitHub.",
		"update_disabled_heading":                   "Automatic updates unavailable",
		"update_disabled_message":                   "This copy of Global Clock can't update itself.",
		"update_disabled_detail":                    "Install a signed release build to receive updates, or download the latest release from GitHub.",
		"update_error_heading":                      "Couldn't check for updates",
		"update_error_message":                      "Something went wrong while checking for updates.",
		"update_error_detail":                       "Please try again. If it keeps happening, download the latest release from GitHub.",
		"update_rate_message":                       "GitHub is temporarily limiting requests.",
		"update_rate_detail":                        "Please wait a few minutes and try again.",
		"update_network_heading":                    "Couldn't reach GitHub",
		"update_network_message":                    "Check your internet connection and try again.",
		"btn_close":                                 "Close",
		"btn_check_again":                           "Check Again",
		"btn_later":                                 "Later",
		"btn_install":                               "Install Update",
		"btn_cancel":                                "Cancel",
		"btn_restart":                               "Restart Now",
		"btn_releases":                              "Open Releases",
		"btn_github":                                "Open GitHub repository",
		"whatsnew_title":                            "What's New",
		"btn_retry":                                 "Try Again",
		"settings_title":                            "Settings",
		"settings_tab_general":                      "General",
		"settings_tab_face":                         "Face",
		"settings_tab_about":                        "About",
		"window_minimize":                           "Minimize",
		"window_fullscreen":                         "Fullscreen",
		"window_restore":                            "Exit fullscreen",
		"settings_appearance":                       "Appearance",
		"settings_theme":                            "Theme",
		"theme_system":                              "System",
		"theme_light":                               "Light",
		"theme_dark":                                "Dark",
		"update_notice_fmt":                         "Update available · v%s",
		"settings_clock":                            "Clock",
		"settings_time_format":                      "Time format",
		"format_24":                                 "24-hour",
		"format_12":                                 "12-hour",
		"settings_always_on_top":                    "Always on top",
		"settings_always_on_top_on":                 "Always on top: On",
		"settings_always_on_top_off":                "Always on top: Off",
		"settings_updates":                          "Updates",
		"settings_version_fmt":                      "Version %s",
		"settings_update_available_fmt":             "Update available: v%s",
		"settings_update_uptodate":                  "You're up to date.",
		"settings_update_auto":                      "Checks automatically after launch and once a day.",
		"btn_check_updates":                         "Check for Updates",
		"settings_language":                         "Language",
		"lang_system":                               "System language",
		"lang_english":                              "English",
		"lang_chinese":                              "简体中文",
		"settings_start_at_login":                   "Start with Windows",
		"settings_start_at_login_on":                "Start with Windows: On",
		"settings_start_at_login_off":               "Start with Windows: Off",
		"settings_login_failed":                     "Couldn't change the startup setting.",
		"settings_handwriting":                      "Handwriting",
		"settings_font_hint":                        "Used by the handwritten faces.",
		"font_system":                               "System script",
		"settings_text_color":                       "Text color",
		"color_auto":                                "Black / White",
		"color_white":                               "White",
		"color_black":                               "Black",
		"color_gray":                                "Gray",
		"color_red":                                 "Red",
		"color_orange":                              "Orange",
		"color_yellow":                              "Yellow",
		"color_green":                               "Green",
		"color_teal":                                "Teal",
		"color_blue":                                "Blue",
		"color_purple":                              "Purple",
		"color_pink":                                "Pink",
		"color_custom":                              "Custom…",
		"color_back":                                "Back",
		"color_done":                                "Done",
		"color_eyedrop":                             "Pick from Screen",
		"settings_face_style":                       "Face style",
		"settings_face_tab_style":                   "Style",
		"settings_face_tab_background":              "Background",
		"settings_face_background_hint":             "This background belongs to the selected face only.",
		"settings_previous_title":                   "Previous face",
		"settings_previous_hint":                    "Preview the previous face style. Restoring updates only the face draft until you save.",
		"btn_restore_previous":                      "Restore previous face",
		"settings_previous_empty":                   "No previous face yet.",
		"settings_previous_face_fmt":                "Face: %s",
		"settings_previous_theme_fmt":               "Theme: %s",
		"settings_previous_zone_fmt":                "Time zone: %s",
		"settings_previous_format_fmt":              "Time format: %s",
		"settings_previous_background_fmt":          "Background: %s",
		"settings_previous_font_fmt":                "Font: %s",
		"settings_previous_ink_fmt":                 "Text style: %s",
		"settings_face_preview":                     "Preview",
		"btn_save":                                  "Save",
		"btn_previous_settings":                     "Previous face",
		"settings_unsaved_preview":                  "Unsaved face changes",
		"settings_time_zone":                        "Time zone",
		"settings_time_zone_hint":                   "Sets the clock's local time and day cycle.",
		"btn_change_zone":                           "Change Time Zone…",
		"settings_time_zone_picker":                 "Choose time zone",
		"settings_time_zone_now_fmt":                "Local time %s",
		"settings_window":                           "Window",
		"settings_text_style":                       "Style",
		"ink_kind_solid":                            "Solid",
		"ink_kind_gradient":                         "Gradient",
		"ink_kind_glass":                            "Liquid Glass",
		"ink_gradient_sunset":                       "Sunset",
		"ink_gradient_ocean":                        "Ocean",
		"ink_gradient_aurora":                       "Aurora",
		"ink_gradient_candy":                        "Candy",
		"ink_gradient_gold":                         "Gold",
		"ink_gradient_neon":                         "Neon",
		"ink_gradient_galaxy":                       "Galaxy",
		"ink_gradient_mint":                         "Mint",
		"ink_glass_clear":                           "Clear",
		"ink_glass_frosted":                         "Frosted",
		"ink_glass_prism":                           "Prism",
		"ink_gradient_hint":                         "A shimmering blend across the clock text.",
		"ink_glass_hint":                            "Refracts the background through the letters.",
		"settings_background":                       "Background",
		"settings_background_mode":                  "Mode",
		"settings_background_mode_single":           "Single",
		"settings_background_mode_rotate":           "Rotate",
		"settings_background_interval":              "Every",
		"settings_background_rotating_fmt":          "Rotating · %s",
		"settings_dynamic":                          "Dynamic",
		"wallpaper_live_aurora":                     "Aurora Flow",
		"wallpaper_live_stars":                      "Night Drift",
		"wallpaper_live_water":                      "Water Light",
		"wallpaper_set_daycycle":                    "Day Cycle",
		"wallpaper_interval_5":                      "5 min",
		"wallpaper_interval_15":                     "15 min",
		"wallpaper_interval_30":                     "30 min",
		"wallpaper_interval_60":                     "1 hour",
		"wallpaper_interval_1440":                   "1 day",
		"settings_background_none":                  "No image",
		"settings_background_error":                 "Couldn't load that image.",
		"settings_background_pick_title":            "Choose background image",
		"btn_choose_image":                          "Choose Image…",
		"settings_background_none_item":             "No background",
		"settings_background_online":                "Online gallery",
		"settings_background_online_hint":           "Fresh photos from the web, cached on this device.",
		"settings_background_online_loading":        "Loading gallery…",
		"settings_background_online_loading_more":   "Loading more…",
		"settings_background_online_error":          "Couldn't load the online gallery.",
		"settings_background_online_retry":          "Retry",
		"settings_background_online_downloading":    "Downloading…",
		"settings_background_online_download_error": "Couldn't download that image.",
		"settings_background_online_by_fmt":         "Photo by %s",
		"settings_background_online_name":           "Online photo",
		"settings_background_online_source":         "Photos from Picsum",
		"settings_background_online_prev":           "Previous",
		"settings_background_online_next":           "Next",
		"settings_background_online_page_fmt":       "Page %d",
		"settings_background_online_empty":          "No more photos.",
		"settings_background_cache":                 "Online image cache",
		"settings_background_cache_count_one":       "1 cached online image",
		"settings_background_cache_count_fmt":       "%d cached online images",
		"settings_background_cache_inuse_fmt":       "%d in use, kept when clearing",
		"settings_background_cache_none":            "No cached online images.",
		"settings_background_cache_clear":           "Clear Image Cache",
		"settings_background_cache_view":            "View Cache",
		"settings_background_cache_gallery":         "Cached online images",
		"settings_background_cache_photo_fmt":       "Photo #%s",
		"settings_background_cache_inuse":           "In use",
		"settings_background_cache_delete_fmt":      "Remove cached photo %s",
		"settings_background_cache_keep_hint":       "Images in use can't be removed.",
		"settings_background_cache_removed_fmt":     "Removed cached photo #%s.",
		"settings_background_cache_cleared_one":     "Cleared 1 cached image.",
		"settings_background_cache_cleared_fmt":     "Cleared %d cached images.",
		"bg_preset_mountain_lake":                   "Mountain dusk",
		"bg_preset_beach":                           "Beach sunset",
		"bg_preset_forest":                          "Forest light",
		"bg_preset_misty_mountain":                  "Misty ridge",
		"bg_preset_night_peak":                      "Starry peak",
		"bg_preset_alpine_lake":                     "Emerald lake",
		"bg_preset_brutalist_geometry":              "Brutal geometry",
		"bg_preset_concrete_stairs":                 "Concrete stairs",
		"bg_preset_dune_ripples":                    "Dune ripples",
		"bg_preset_fog_forest":                      "Fog forest",
		"bg_preset_dusk_cliff":                      "Dusk cliff",
		"bg_preset_lone_streetlight":                "Lone streetlight",
		"tray_tooltip":                              "Global Clock",
		"tray_toggle":                               "Show / Hide Clock",
		"tray_settings":                             "Settings…",
		"tray_check_updates":                        "Check for Updates…",
		"tray_pin":                                  "Pin on Top",
		"tray_quit":                                 "Quit Global Clock",
		"tray_update_tip_fmt":                       "Global Clock — update %s available",
	},
	langZH: {
		"choose_place":                              "选择时区",
		"choose_face":                               "选择表盘",
		"check_updates":                             "检查更新",
		"update_available_fmt":                      "有可用更新：%s",
		"unpin":                                     "取消置顶",
		"pin":                                       "置顶",
		"close":                                     "关闭",
		"face_classic":                              "经典表盘",
		"face_handwritten":                          "手写表盘",
		"face_flip":                                 "翻页时钟",
		"face_script":                               "手写文字",
		"face_ios":                                  "iOS 时钟",
		"face_numerals_duo":                         "双行数字",
		"face_numerals_mono":                        "单行数字",
		"face_stripes":                              "条纹",
		"face_typograph":                            "字体排印",
		"face_california":                           "加州",
		"face_gmt":                                  "GMT",
		"face_contour":                              "轮廓",
		"face_exactograph":                          "精准时图",
		"pinned":                                    "置顶",
		"all_places":                                "全部地区",
		"pin_place_fmt":                             "置顶 %s",
		"unpin_place_fmt":                           "取消置顶 %s",
		"update_title":                              "软件更新",
		"update_eyebrow_fmt":                        "GLOBAL CLOCK  ·  版本 %s",
		"update_checking_heading":                   "正在检查更新",
		"update_checking_message":                   "正在 GitHub 上查找最新版本…",
		"update_checking_detail":                    "通常只需片刻。",
		"update_uptodate_heading":                   "已是最新版本",
		"update_uptodate_message":                   "Global Clock %s 已是最新版本。",
		"update_no_release":                         "GitHub 上尚未发布可用版本，请稍后再试。",
		"update_available_heading":                  "有可用更新",
		"update_available_message":                  "版本 %s 已发布，当前版本 %s。",
		"update_released_fmt":                       "发布于 %s",
		"update_no_notes":                           "暂无更新说明。",
		"update_downloading_heading":                "正在下载更新",
		"update_downloading_message":                "正在下载版本 %s，请保持 Global Clock 打开直到完成。",
		"update_download_canceled":                  "已取消下载，准备好后可随时重新安装更新。",
		"update_installed_heading":                  "重启以完成更新",
		"update_installed_message":                  "Global Clock %s 已安装完成。",
		"update_installed_detail":                   "重启应用即可使用新版本。",
		"update_install_error_heading":              "更新未完成",
		"update_install_error_message":              "无法安装更新，请重试。",
		"update_install_error_detail":               "如果问题持续出现，请前往 GitHub 下载最新版本。",
		"update_disabled_heading":                   "无法自动更新",
		"update_disabled_message":                   "当前这份 Global Clock 无法自行更新。",
		"update_disabled_detail":                    "请安装签名发布版本以接收更新，或前往 GitHub 下载最新版本。",
		"update_error_heading":                      "无法检查更新",
		"update_error_message":                      "检查更新时出现问题。",
		"update_error_detail":                       "请重试；如果问题持续出现，请前往 GitHub 下载最新版本。",
		"update_rate_message":                       "GitHub 暂时限制了请求频率。",
		"update_rate_detail":                        "请等待几分钟后重试。",
		"update_network_heading":                    "无法连接 GitHub",
		"update_network_message":                    "请检查网络连接后重试。",
		"btn_close":                                 "关闭",
		"btn_check_again":                           "重新检查",
		"btn_later":                                 "稍后",
		"btn_install":                               "安装更新",
		"btn_cancel":                                "取消",
		"btn_restart":                               "立即重启",
		"btn_releases":                              "打开发布页",
		"btn_github":                                "打开 GitHub 仓库",
		"whatsnew_title":                            "更新内容",
		"btn_retry":                                 "重试",
		"settings_title":                            "设置",
		"settings_tab_general":                      "通用",
		"settings_tab_face":                         "表盘",
		"settings_tab_about":                        "关于",
		"window_minimize":                           "最小化",
		"window_fullscreen":                         "全屏",
		"window_restore":                            "退出全屏",
		"settings_appearance":                       "外观",
		"settings_theme":                            "主题",
		"theme_system":                              "跟随系统",
		"theme_light":                               "浅色",
		"theme_dark":                                "深色",
		"update_notice_fmt":                         "有可用更新 · v%s",
		"settings_clock":                            "时钟",
		"settings_time_format":                      "时间格式",
		"format_24":                                 "24 小时制",
		"format_12":                                 "12 小时制",
		"settings_always_on_top":                    "窗口置顶",
		"settings_always_on_top_on":                 "窗口置顶：开",
		"settings_always_on_top_off":                "窗口置顶：关",
		"settings_updates":                          "更新",
		"settings_version_fmt":                      "版本 %s",
		"settings_update_available_fmt":             "有可用更新：v%s",
		"settings_update_uptodate":                  "当前已是最新版本。",
		"settings_update_auto":                      "启动后自动检查，之后每天检查一次。",
		"btn_check_updates":                         "检查更新",
		"settings_language":                         "语言",
		"lang_system":                               "跟随系统语言",
		"lang_english":                              "English",
		"lang_chinese":                              "简体中文",
		"settings_start_at_login":                   "随 Windows 启动",
		"settings_start_at_login_on":                "随 Windows 启动：开",
		"settings_start_at_login_off":               "随 Windows 启动：关",
		"settings_login_failed":                     "无法修改开机启动设置。",
		"settings_handwriting":                      "手写字体",
		"settings_font_hint":                        "用于手写表盘和手写文字。",
		"font_system":                               "系统手写",
		"settings_text_color":                       "文字颜色",
		"color_auto":                                "黑白",
		"color_white":                               "白色",
		"color_black":                               "黑色",
		"color_gray":                                "灰色",
		"color_red":                                 "红色",
		"color_orange":                              "橙色",
		"color_yellow":                              "黄色",
		"color_green":                               "绿色",
		"color_teal":                                "青色",
		"color_blue":                                "蓝色",
		"color_purple":                              "紫色",
		"color_pink":                                "粉色",
		"color_custom":                              "自定义…",
		"color_back":                                "返回",
		"color_done":                                "完成",
		"color_eyedrop":                             "从屏幕吸色",
		"settings_face_style":                       "表盘样式",
		"settings_face_tab_style":                   "样式",
		"settings_face_tab_background":              "背景",
		"settings_face_background_hint":             "背景图片仅保存在当前表盘下。",
		"settings_previous_title":                   "上一次表盘",
		"settings_previous_hint":                    "预览上一次表盘样式。恢复后仅更新表盘草稿，保存后才会应用。",
		"btn_restore_previous":                      "恢复上一次表盘",
		"settings_previous_empty":                   "还没有上一次表盘。",
		"settings_previous_face_fmt":                "表盘：%s",
		"settings_previous_theme_fmt":               "主题：%s",
		"settings_previous_zone_fmt":                "时区：%s",
		"settings_previous_format_fmt":              "时间格式：%s",
		"settings_previous_background_fmt":          "背景：%s",
		"settings_previous_font_fmt":                "字体：%s",
		"settings_previous_ink_fmt":                 "文字样式：%s",
		"settings_face_preview":                     "预览",
		"btn_save":                                  "保存",
		"btn_previous_settings":                     "返回上一次表盘",
		"settings_unsaved_preview":                  "表盘有未保存的更改",
		"settings_time_zone":                        "时区",
		"settings_time_zone_hint":                   "决定时钟的本地时间与四时轮转。",
		"btn_change_zone":                           "更改时区…",
		"settings_time_zone_picker":                 "选择时区",
		"settings_time_zone_now_fmt":                "当地时间 %s",
		"settings_window":                           "窗口",
		"settings_text_style":                       "样式",
		"ink_kind_solid":                            "纯色",
		"ink_kind_gradient":                         "渐变",
		"ink_kind_glass":                            "液态玻璃",
		"ink_gradient_sunset":                       "日落",
		"ink_gradient_ocean":                        "海洋",
		"ink_gradient_aurora":                       "极光",
		"ink_gradient_candy":                        "糖果",
		"ink_gradient_gold":                         "流金",
		"ink_gradient_neon":                         "霓虹",
		"ink_gradient_galaxy":                       "星河",
		"ink_gradient_mint":                         "薄荷",
		"ink_glass_clear":                           "清透",
		"ink_glass_frosted":                         "磨砂",
		"ink_glass_prism":                           "虹彩",
		"ink_gradient_hint":                         "为时钟文字铺上流动的色彩。",
		"ink_glass_hint":                            "让背景透过文字折射出玻璃质感。",
		"settings_background":                       "背景图片",
		"settings_background_mode":                  "模式",
		"settings_background_mode_single":           "单张",
		"settings_background_mode_rotate":           "轮换",
		"settings_background_interval":              "间隔",
		"settings_background_rotating_fmt":          "轮换中 · %s",
		"settings_dynamic":                          "动态壁纸",
		"wallpaper_live_aurora":                     "极光流影",
		"wallpaper_live_stars":                      "星夜微光",
		"wallpaper_live_water":                      "水光微澜",
		"wallpaper_set_daycycle":                    "四时轮转",
		"wallpaper_interval_5":                      "5 分钟",
		"wallpaper_interval_15":                     "15 分钟",
		"wallpaper_interval_30":                     "30 分钟",
		"wallpaper_interval_60":                     "1 小时",
		"wallpaper_interval_1440":                   "1 天",
		"settings_background_none":                  "未设置",
		"settings_background_error":                 "无法加载该图片。",
		"settings_background_pick_title":            "选择背景图片",
		"btn_choose_image":                          "选择图片…",
		"settings_background_none_item":             "无背景图",
		"settings_background_online":                "在线图库",
		"settings_background_online_hint":           "从网络加载并缓存在本机的图片。",
		"settings_background_online_loading":        "正在加载图库…",
		"settings_background_online_loading_more":   "正在加载更多…",
		"settings_background_online_error":          "无法加载在线图库。",
		"settings_background_online_retry":          "重试",
		"settings_background_online_downloading":    "正在下载…",
		"settings_background_online_download_error": "无法下载该图片。",
		"settings_background_online_by_fmt":         "摄影：%s",
		"settings_background_online_name":           "在线图片",
		"settings_background_online_source":         "图片来自 Picsum",
		"settings_background_online_prev":           "上一页",
		"settings_background_online_next":           "下一页",
		"settings_background_online_page_fmt":       "第 %d 页",
		"settings_background_online_empty":          "没有更多图片。",
		"settings_background_cache":                 "在线图片缓存",
		"settings_background_cache_count_one":       "已缓存 1 张在线图片",
		"settings_background_cache_count_fmt":       "已缓存 %d 张在线图片",
		"settings_background_cache_inuse_fmt":       "%d 张正在使用，清理时保留",
		"settings_background_cache_none":            "暂无在线图片缓存。",
		"settings_background_cache_clear":           "清除图片缓存",
		"settings_background_cache_view":            "查看缓存",
		"settings_background_cache_gallery":         "已缓存的在线图片",
		"settings_background_cache_photo_fmt":       "图片 #%s",
		"settings_background_cache_inuse":           "使用中",
		"settings_background_cache_delete_fmt":      "移除缓存的图片 %s",
		"settings_background_cache_keep_hint":       "正在使用的图片无法移除。",
		"settings_background_cache_removed_fmt":     "已移除缓存的图片 #%s。",
		"settings_background_cache_cleared_one":     "已清理 1 张缓存图片。",
		"settings_background_cache_cleared_fmt":     "已清理 %d 张缓存图片。",
		"bg_preset_mountain_lake":                   "雪山云海",
		"bg_preset_beach":                           "海滩日落",
		"bg_preset_forest":                          "林间阳光",
		"bg_preset_misty_mountain":                  "云雾山脊",
		"bg_preset_night_peak":                      "星空山峰",
		"bg_preset_alpine_lake":                     "碧绿湖泊",
		"bg_preset_brutalist_geometry":              "粗野几何",
		"bg_preset_concrete_stairs":                 "混凝土阶梯",
		"bg_preset_dune_ripples":                    "沙丘波纹",
		"bg_preset_fog_forest":                      "雾中森林",
		"bg_preset_dusk_cliff":                      "暮色海崖",
		"bg_preset_lone_streetlight":                "孤灯",
		"tray_tooltip":                              "Global Clock",
		"tray_toggle":                               "显示/隐藏时钟",
		"tray_settings":                             "设置…",
		"tray_check_updates":                        "检查更新…",
		"tray_pin":                                  "窗口置顶",
		"tray_quit":                                 "退出 Global Clock",
		"tray_update_tip_fmt":                       "Global Clock — 有可用更新 %s",
	},
}

type placeText struct {
	Country string
	City    string
}

var placeTexts = map[Lang]map[string]placeText{
	langEN: {
		"belgrade":     {"Serbia", "Belgrade"},
		"shanghai":     {"China", "Shanghai"},
		"buenos-aires": {"Argentina", "Buenos Aires"},
		"sydney":       {"Australia", "Sydney"},
		"vienna":       {"Austria", "Vienna"},
		"sao-paulo":    {"Brazil", "São Paulo"},
		"toronto":      {"Canada", "Toronto"},
		"santiago":     {"Chile", "Santiago"},
		"bogota":       {"Colombia", "Bogotá"},
		"prague":       {"Czechia", "Prague"},
		"copenhagen":   {"Denmark", "Copenhagen"},
		"cairo":        {"Egypt", "Cairo"},
		"helsinki":     {"Finland", "Helsinki"},
		"paris":        {"France", "Paris"},
		"berlin":       {"Germany", "Berlin"},
		"athens":       {"Greece", "Athens"},
		"budapest":     {"Hungary", "Budapest"},
		"mumbai":       {"India", "Mumbai"},
		"jakarta":      {"Indonesia", "Jakarta"},
		"dublin":       {"Ireland", "Dublin"},
		"jerusalem":    {"Israel", "Jerusalem"},
		"rome":         {"Italy", "Rome"},
		"tokyo":        {"Japan", "Tokyo"},
		"nairobi":      {"Kenya", "Nairobi"},
		"mexico-city":  {"Mexico", "Mexico City"},
		"casablanca":   {"Morocco", "Casablanca"},
		"kathmandu":    {"Nepal", "Kathmandu"},
		"amsterdam":    {"Netherlands", "Amsterdam"},
		"auckland":     {"New Zealand", "Auckland"},
		"oslo":         {"Norway", "Oslo"},
		"warsaw":       {"Poland", "Warsaw"},
		"lisbon":       {"Portugal", "Lisbon"},
		"bucharest":    {"Romania", "Bucharest"},
		"moscow":       {"Russia", "Moscow"},
		"riyadh":       {"Saudi Arabia", "Riyadh"},
		"singapore":    {"Singapore", "Singapore"},
		"johannesburg": {"South Africa", "Johannesburg"},
		"seoul":        {"South Korea", "Seoul"},
		"madrid":       {"Spain", "Madrid"},
		"stockholm":    {"Sweden", "Stockholm"},
		"zurich":       {"Switzerland", "Zurich"},
		"tehran":       {"Iran", "Tehran"},
		"kuala-lumpur": {"Malaysia", "Kuala Lumpur"},
		"manila":       {"Philippines", "Manila"},
		"bangkok":      {"Thailand", "Bangkok"},
		"istanbul":     {"Türkiye", "Istanbul"},
		"dubai":        {"UAE", "Dubai"},
		"london":       {"United Kingdom", "London"},
		"new-york":     {"United States", "New York"},
		"chicago":      {"United States", "Chicago"},
		"los-angeles":  {"United States", "Los Angeles"},
		"ho-chi-minh":  {"Vietnam", "Ho Chi Minh City"},
		"lagos":        {"Nigeria", "Lagos"},
		"lima":         {"Peru", "Lima"},
	},
	langZH: {
		"belgrade":     {"塞尔维亚", "贝尔格莱德"},
		"shanghai":     {"中国", "上海"},
		"buenos-aires": {"阿根廷", "布宜诺斯艾利斯"},
		"sydney":       {"澳大利亚", "悉尼"},
		"vienna":       {"奥地利", "维也纳"},
		"sao-paulo":    {"巴西", "圣保罗"},
		"toronto":      {"加拿大", "多伦多"},
		"santiago":     {"智利", "圣地亚哥"},
		"bogota":       {"哥伦比亚", "波哥大"},
		"prague":       {"捷克", "布拉格"},
		"copenhagen":   {"丹麦", "哥本哈根"},
		"cairo":        {"埃及", "开罗"},
		"helsinki":     {"芬兰", "赫尔辛基"},
		"paris":        {"法国", "巴黎"},
		"berlin":       {"德国", "柏林"},
		"athens":       {"希腊", "雅典"},
		"budapest":     {"匈牙利", "布达佩斯"},
		"mumbai":       {"印度", "孟买"},
		"jakarta":      {"印度尼西亚", "雅加达"},
		"dublin":       {"爱尔兰", "都柏林"},
		"jerusalem":    {"以色列", "耶路撒冷"},
		"rome":         {"意大利", "罗马"},
		"tokyo":        {"日本", "东京"},
		"nairobi":      {"肯尼亚", "内罗毕"},
		"mexico-city":  {"墨西哥", "墨西哥城"},
		"casablanca":   {"摩洛哥", "卡萨布兰卡"},
		"kathmandu":    {"尼泊尔", "加德满都"},
		"amsterdam":    {"荷兰", "阿姆斯特丹"},
		"auckland":     {"新西兰", "奥克兰"},
		"oslo":         {"挪威", "奥斯陆"},
		"warsaw":       {"波兰", "华沙"},
		"lisbon":       {"葡萄牙", "里斯本"},
		"bucharest":    {"罗马尼亚", "布加勒斯特"},
		"moscow":       {"俄罗斯", "莫斯科"},
		"riyadh":       {"沙特阿拉伯", "利雅得"},
		"singapore":    {"新加坡", "新加坡"},
		"johannesburg": {"南非", "约翰内斯堡"},
		"seoul":        {"韩国", "首尔"},
		"madrid":       {"西班牙", "马德里"},
		"stockholm":    {"瑞典", "斯德哥尔摩"},
		"zurich":       {"瑞士", "苏黎世"},
		"tehran":       {"伊朗", "德黑兰"},
		"kuala-lumpur": {"马来西亚", "吉隆坡"},
		"manila":       {"菲律宾", "马尼拉"},
		"bangkok":      {"泰国", "曼谷"},
		"istanbul":     {"土耳其", "伊斯坦布尔"},
		"dubai":        {"阿联酋", "迪拜"},
		"london":       {"英国", "伦敦"},
		"new-york":     {"美国", "纽约"},
		"chicago":      {"美国", "芝加哥"},
		"los-angeles":  {"美国", "洛杉矶"},
		"ho-chi-minh":  {"越南", "胡志明市"},
		"lagos":        {"尼日利亚", "拉各斯"},
		"lima":         {"秘鲁", "利马"},
	},
}

func (l Lang) placeText(id string) placeText {
	if m, ok := placeTexts[l.code()]; ok {
		if p, ok := m[id]; ok {
			return p
		}
	}
	if p, ok := placeTexts[langEN][id]; ok {
		return p
	}
	return placeText{Country: id, City: id}
}

func (l Lang) placeCity(id string) string {
	return l.placeText(id).City
}

func (l Lang) placeLabel(id string) string {
	p := l.placeText(id)
	return p.Country + " · " + p.City
}

func (l Lang) faceLabel(face int) string {
	switch face {
	case faceClassic:
		return l.tr("face_classic")
	case faceHandwritten:
		return l.tr("face_handwritten")
	case faceFlip:
		return l.tr("face_flip")
	case faceScript:
		return l.tr("face_script")
	case faceIOS:
		return l.tr("face_ios")
	case faceNumeralsDuo:
		return l.tr("face_numerals_duo")
	case faceNumeralsMono:
		return l.tr("face_numerals_mono")
	case faceStripes:
		return l.tr("face_stripes")
	case faceTypograph:
		return l.tr("face_typograph")
	case faceCalifornia:
		return l.tr("face_california")
	case faceGMT:
		return l.tr("face_gmt")
	case faceContour:
		return l.tr("face_contour")
	case faceExactograph:
		return l.tr("face_exactograph")
	}
	return l.tr("face_classic")
}

func flipBadgeTextLang(t time.Time, hour12 bool, lang Lang) string {
	if lang.code() == langZH {
		wd := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}[t.Weekday()]
		date := fmt.Sprintf("%s %02d", wd, t.Day())
		if hour12 {
			if t.Hour() < 12 {
				return date + " · 上午"
			}
			return date + " · 下午"
		}
		return date
	}
	date := strings.ToUpper(t.Format("Mon 02"))
	if hour12 {
		if t.Hour() < 12 {
			return date + " · AM"
		}
		return date + " · PM"
	}
	return date
}

func formatReleaseDate(lang Lang, t time.Time) string {
	if t.IsZero() {
		return ""
	}
	if lang.code() == langZH {
		return fmt.Sprintf("%d年%d月%d日", t.Year(), int(t.Month()), t.Day())
	}
	return t.Format("Jan 2, 2006")
}
