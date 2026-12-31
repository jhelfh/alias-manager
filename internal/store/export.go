package store

import "strings"

const ExportSentinel = "__alias_manager_export_complete=1"

func Quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func Export(list []Alias) string {
	var b strings.Builder
	b.WriteString("__alias_manager_export=(\n")
	for _, a := range list {
		b.WriteString(Quote(a.Name))
		b.WriteByte(' ')
		b.WriteString(Quote(a.Command))
		b.WriteByte('\n')
	}
	b.WriteString(")\n")
	b.WriteString(ExportSentinel)
	b.WriteByte('\n')
	return b.String()
}
