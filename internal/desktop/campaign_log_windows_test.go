package desktop

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"
)

func TestCampaignLogSettings(t *testing.T) {
	if unsafe.Sizeof(campaignOpenFile{}) != 152 {
		t.Fatal("unexpected Win64 OPENFILENAMEW layout")
	}
	root := t.TempDir()
	u := campaignWindow{savePath: filepath.Join(root, "campaign.json")}
	if err := u.loadLogPath(); err != nil || u.logPath != defaultCampaignLog {
		t.Fatal(u.logPath, err)
	}
	u.t.Identify("Hero")
	u.t.Manual = map[string]map[string]bool{"Hero": {"G1_2": true}}
	dir := filepath.Join(root, "Путь с пробелами")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "Client.txt")
	line := time.Now().Format("2006/01/02 15:04:05") + " 1 abc [INFO Client 7] : Other (Monk) is now level 5\r\n"
	if err := os.WriteFile(path, []byte(line), 0600); err != nil {
		t.Fatal(err)
	}
	if err := u.setLogPath(path); err != nil {
		t.Fatal(err)
	}
	if u.t.Name != "Other" || !u.t.Manual["Hero"]["G1_2"] || u.logPath != path {
		t.Fatal("switch failed")
	}
	for _, bad := range []string{filepath.Join(root, "Client.txt"), u.logSetting()} {
		if err := u.setLogPath(bad); err == nil || u.logPath != path || u.t.Name != "Other" {
			t.Fatal("invalid selection changed the active log")
		}
	}
	restart := campaignWindow{savePath: u.savePath}
	if err := restart.loadLogPath(); err != nil || restart.logPath != path {
		t.Fatal(restart.logPath, err)
	}
	restart.logPath = "override"
	if err := restart.loadLogPath(); err != nil || restart.logPath != "override" {
		t.Fatal("lost -log override")
	}
}
