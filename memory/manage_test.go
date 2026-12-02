package memory

import (
	"reflect"
	"testing"
)

func TestManageMemories(t *testing.T) {
	dir := t.TempDir()

	if err := Add(dir, "Use Roman Hinglish"); err != nil {
		t.Fatal(err)
	}
	if err := Add(dir, "Explain code simply"); err != nil {
		t.Fatal(err)
	}

	want := []string{"Use Roman Hinglish", "Explain code simply"}
	if got := Entries(dir); !reflect.DeepEqual(got, want) {
		t.Fatalf("Entries() = %v, want %v", got, want)
	}

	if err := Update(dir, 1, "Use Roman Hinglish and English"); err != nil {
		t.Fatal(err)
	}
	if err := Delete(dir, 2); err != nil {
		t.Fatal(err)
	}

	want = []string{"Use Roman Hinglish and English"}
	if got := Entries(dir); !reflect.DeepEqual(got, want) {
		t.Fatalf("after update/delete = %v, want %v", got, want)
	}

	if err := Delete(dir, 5); err == nil {
		t.Fatal("expected invalid index error")
	}
	if err := Update(dir, 1, "   "); err == nil {
		t.Fatal("expected empty memory error")
	}
}
