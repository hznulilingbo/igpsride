package Igps

import (
	"testing"
)

const (
	userName = ""
	password = ""
	token    = ""
	filePath = ""
)

func TestLogin(t *testing.T) {
	igps := NewIgps(userName, password, "", filePath)
	err := igps.Login()
	t.Log(err)
}

func TestGetActivityList(t *testing.T) {
	igps := NewIgps("", "", token, filePath)
	rsp, err := igps.GetActivityList(1, "", "")
	if err == nil {
		t.Log(rsp.Data.TotalRows)
	} else {
		t.Log(err)
	}
}

func TestGetActivityDownLoadUrl(t *testing.T) {
	igps := NewIgps("", "", token, filePath)
	url, err := igps.GetActivityDownLoadUrl("")
	if err == nil {
		t.Log(url)
	} else {
		t.Log(err)
	}
}

func TestGetFit(t *testing.T) {
	igps := NewIgps("", "", token, filePath)
	err := igps.GetFit("", "1.fit")
	if err != nil {
		t.Log(err)
	}
}

func TestDownloadFitFiles(t *testing.T) {
	igps := NewIgps(userName, password, "", filePath)
	err := igps.DownloadFitFiles("", "")
	if err != nil {
		t.Log(err)
	}
}
