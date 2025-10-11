	os.Setenv("DOTMAN_MAX_BACKUPS", "7")
	os.Setenv("DOTMAN_MAX_FILE_MB", "3.5")
	os.Setenv("DOTMAN_MAX_REQUEST_MB", "12")
	os.Setenv("DOTMAN_DISABLE_NEWLINE_NORMALIZE", "true")
	ApplyEnv(&c)
	if c.Port != 1234 || c.DataDir != "/tmp/data" || c.Token != "tok123" || !c.DisableNewlineNorm {
		t.Fatalf("env not applied: %+v", c)
	}
	if len(c.HostUsers) != 3 || c.HostUsers[1] != "alice" || c.HostUsers[2] != "bob" {
		t.Fatalf("unexpected users slice: %#v", c.HostUsers)
	}
	if len(c.IncludePatterns) != 2 {
		t.Fatalf("include patterns not set: %#v", c.IncludePatterns)
	}
	if d := c.BackupInterval; d != 30*time.Minute {
		t.Fatalf("backup interval wrong: %v", d)
	}
	if c.MaxBackups != 7 {
		t.Fatalf("max backups wrong")
	}
	if c.MaxFileSizeBytes != int64(3.5*1024*1024) {
		t.Fatalf("max file size bytes wrong: %d", c.MaxFileSizeBytes)
	}
	if c.MaxRequestSizeBytes != int64(12*1024*1024) {
		t.Fatalf("max req size wrong")
	}
}

func TestFilteredSplit(t *testing.T) {
	got := filteredSplit("a, b,, ,c ")
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("want %v got %v", want, got)
	}
}
