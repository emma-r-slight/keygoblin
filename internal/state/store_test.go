package state

import "testing"

func TestIntroSeenMarker(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if store.IntroSeen() {
		t.Fatal("IntroSeen() = true before marker is written")
	}

	if err := store.MarkIntroSeen(); err != nil {
		t.Fatal(err)
	}

	if !store.IntroSeen() {
		t.Fatal("IntroSeen() = false after marker is written")
	}
}
