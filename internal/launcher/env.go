package launcher

import (
	"path/filepath"
	"sort"
	"strings"
)

const snapOrigSuffix = "_VSCODE_SNAP_ORIG"

var snapRuntimeVars = []string{
	"GTK_PATH", "GTK_EXE_PREFIX", "GTK_IM_MODULE_FILE", "GTK_DATA_PREFIX",
	"GIO_MODULE_DIR", "GIO_LAUNCHED_DESKTOP_FILE", "GIO_LAUNCHED_DESKTOP_FILE_PID",
	"GSETTINGS_SCHEMA_DIR", "GDK_PIXBUF_MODULE_FILE", "GDK_PIXBUF_MODULEDIR",
	"GI_TYPELIB_PATH", "LOCPATH", "LD_LIBRARY_PATH", "LD_PRELOAD",
	"FONTCONFIG_FILE", "FONTCONFIG_PATH", "BAMF_DESKTOP_FILE_HINT",
}

var snapPathLists = []string{"XDG_DATA_DIRS", "XDG_CONFIG_DIRS", "PATH"}

func isSnapPath(p string) bool {
	if p == "/snap/bin" || strings.HasPrefix(p, "/snap/bin/") {
		return false
	}
	return strings.HasPrefix(p, "/snap/") || strings.Contains(p, "/snap/") && strings.Contains(p, "/current/")
}

func Sanitize(environ []string) []string {
	env := map[string]string{}
	var order []string
	for _, kv := range environ {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if _, dup := env[k]; !dup {
			order = append(order, k)
		}
		env[k] = v
	}
	snap := false
	for _, k := range order {
		if strings.HasSuffix(k, snapOrigSuffix) || k == "SNAP" || strings.HasPrefix(k, "SNAP_") {
			snap = true
		}
	}
	if !snap {
		return append([]string(nil), environ...)
	}
	restored := map[string]bool{}
	for _, k := range order {
		if !strings.HasSuffix(k, snapOrigSuffix) {
			continue
		}
		base := strings.TrimSuffix(k, snapOrigSuffix)
		if env[k] == "" {
			delete(env, base)
		} else {
			env[base] = env[k]
		}
		restored[base] = true
		delete(env, k)
	}
	for _, k := range snapRuntimeVars {
		if restored[k] {
			continue
		}
		if v, ok := env[k]; ok && (v == "" || strings.Contains(v, "/snap/") || strings.Contains(v, "/snapd/")) {
			delete(env, k)
		}
	}
	for _, k := range snapPathLists {
		if v, ok := env[k]; ok && !restored[k] {
			env[k] = filterList(v)
		}
	}
	for _, k := range order {
		if k == "SNAP" || strings.HasPrefix(k, "SNAP_") {
			delete(env, k)
		}
	}
	var out []string
	for _, k := range order {
		if v, ok := env[k]; ok {
			out = append(out, k+"="+v)
			delete(env, k)
		}
	}
	var rest []string
	for k := range env {
		rest = append(rest, k)
	}
	sort.Strings(rest)
	for _, k := range rest {
		out = append(out, k+"="+env[k])
	}
	return out
}

func filterList(v string) string {
	var keep []string
	for _, p := range strings.Split(v, ":") {
		if p == "" || isSnapPath(filepath.Clean(p)) {
			continue
		}
		keep = append(keep, p)
	}
	return strings.Join(keep, ":")
}

func HasGraphicalSession(environ []string) bool {
	for _, kv := range environ {
		k, v, _ := strings.Cut(kv, "=")
		if (k == "DISPLAY" || k == "WAYLAND_DISPLAY") && v != "" {
			return true
		}
	}
	return false
}
