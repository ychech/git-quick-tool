package main

import "testing"

func TestParseOwnerRepoFromURL(t *testing.T) {
	a := NewApp()
	cases := []struct {
		url         string
		wantOwner   string
		wantRepo    string
	}{
		{"https://github.com/ychech/git-quick-tool.git", "ychech", "git-quick-tool"},
		{"https://github.com/ychech/git-quick-tool", "ychech", "git-quick-tool"},
		{"git@github.com:ychech/git-quick-tool.git", "ychech", "git-quick-tool"},
		{"git@github.com:ychech/git-quick-tool", "ychech", "git-quick-tool"},
		{"https://github.com/ychech/git-quick-tool/", "ychech", "git-quick-tool"},
		{"", "", ""},
	}
	for _, c := range cases {
		got := a.ParseOwnerRepoFromURL(c.url)
		if got.Owner != c.wantOwner || got.Repo != c.wantRepo {
			t.Errorf("ParseOwnerRepoFromURL(%q) = %+v, want owner=%q repo=%q", c.url, got, c.wantOwner, c.wantRepo)
		}
	}
}
