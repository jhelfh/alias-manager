package store

import "strings"

const ExportSentinel = "__alias_manager_export_complete=1"

func Quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func Export(list []Alias) string {
	var b strings.Builder
	b.WriteString("__alias_manager_names=(")
	for i, a := range list {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(Quote(a.Name))
	}
	b.WriteString(")\n")
	for _, a := range list {
		b.WriteString("alias -- ")
		b.WriteString(Quote(a.Name + "=" + a.Command))
		b.WriteByte('\n')
	}
	b.WriteString(ExportSentinel)
	b.WriteByte('\n')
	return b.String()
}
