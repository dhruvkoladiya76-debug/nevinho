package memory

import "testing"

func TestCategorize(t *testing.T) {
	tests := []struct {
		entry string
		want  Category
	}{
		{"always reply in Roman Hinglish", CategoryInstructions},
		{"I prefer concise answers", CategoryPreferences},
		{"Working on Nevinho Discord bot project", CategoryProjects},
		{"I am a BBA student", CategoryPersonal},
		{"Enjoys watching movies", CategoryGeneral},
	}

	for _, tt := range tests {
		t.Run(tt.entry, func(t *testing.T) {
			if got := Categorize(tt.entry); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCategorizedEntriesPreserveIndexes(t *testing.T) {
	dir := t.TempDir()

	_ = Add(dir, "always reply in English")
	_ = Add(dir, "I prefer concise answers")

	entries := CategorizedEntries(dir)

	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	if entries[0].Index != 1 || entries[1].Index != 2 {
		t.Fatal("memory indexes were not preserved")
	}
}

func TestRelevantEntriesFiltersByQuery(t *testing.T) {
	dir := t.TempDir()

	entries := []string{
		"Always reply in Roman Hinglish",
		"I prefer concise answers",
		"Working on Nevinho Discord bot project",
		"I am a BBA student",
	}

	for _, entry := range entries {
		if err := Add(dir, entry); err != nil {
			t.Fatal(err)
		}
	}

	got := RelevantEntries(dir, "Help me debug the Nevinho Discord bot")

	if len(got) != 3 {
		t.Fatalf("got %d entries, want 3: %+v", len(got), got)
	}

	for _, entry := range got {
		if entry.Index == 4 {
			t.Fatal("unrelated BBA memory should not be included")
		}
	}

	if got[0].Category != CategoryInstructions ||
		got[1].Category != CategoryPreferences ||
		got[2].Category != CategoryProjects {
		t.Fatalf("unexpected categories: %+v", got)
	}
}

func TestRelevantEntriesIncludesMatchingPersonalContext(t *testing.T) {
	dir := t.TempDir()

	if err := Add(dir, "I am a BBA student"); err != nil {
		t.Fatal(err)
	}

	got := RelevantEntries(dir, "Help me with BBA college studies")

	if len(got) != 1 || got[0].Category != CategoryPersonal {
		t.Fatalf("matching personal memory was not retrieved: %+v", got)
	}
}
