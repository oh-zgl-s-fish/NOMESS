// Package notice renders the usage notice from current config. The text is not
// a hard-coded snapshot: roots and backup policy are computed each time.
package notice

import (
	"fmt"
	"strings"

	"lyra/internal/config"
)

const Version = "m1-notice-v1"

func Text(cfg config.Config, writable bool) string {
	var roots strings.Builder
	if len(cfg.Library.Roots) == 0 {
		roots.WriteString("- （当前未配置曲库目录）\n")
	}
	for _, r := range cfg.Library.Roots {
		roots.WriteString("- " + r + "\n")
	}
	writeMode := "只读（当前进程无法确认写入权限）"
	if writable {
		writeMode = "可写（由 worker 执行写入）"
	}
	retain := "不保留旧版本"
	if cfg.Write.RetainBackups {
		retain = fmt.Sprintf("保留旧版本 %d 天，最多 %d GB", cfg.Write.BackupKeepDays, cfg.Write.BackupMaxGB)
	}
	return fmt.Sprintf(`使用须知：本服务会写入曲库文件

本服务以它自己的运行用户的身份，在下面这些目录里写文件：
%s
会写什么：
- 修改 FLAC/MP3 的标签（标题、艺人、专辑、年份、曲号等）；
- 写专辑目录的 cover.jpg / cover.png（源为 WebP 时写 cover.webp）；
- 写音频旁的同名 .lrc。

不会做什么：
- 不重命名、不移动、不删除音频；不下载音频、不转码；
- 不修改 navidrome.db；不改曲库之外的任何路径。

写入从哪里来：
- 你在这里手工保存标签/封面/歌词；
- 自动刮削（匹配通过硬门槛）；低置信候选只进审核，不写文件。

每次写入会发生什么（固定流程，不可跳过）：
- 写前先留一份回滚备份；备份做不出来就不写；
- 写入后回读验证标签/封面/歌词，并比对写入前后的音频区哈希；
- 验证不通过会自动恢复备份，原文件回到写入前状态；恢复也失败会明确告警并保留现场；
- 验证通过后，是否继续保留旧版本供以后 Undo 由配置决定（当前：%s）。

请确认：
- 你已备份或快照曲库；
- 本服务的运行用户对上述目录有写权限（没有权限时本服务是只读模式）；
- 自动匹配可能出错；第一次请先在曲库副本上跑一轮并 undo，确认备份/恢复正常。

当前写入能力：%s
`, roots.String(), retain, writeMode)
}
