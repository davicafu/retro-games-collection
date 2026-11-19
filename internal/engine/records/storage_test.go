package records

import (
	"errors"
	"testing"
)

// memStorage is a Storage held in memory, as a browser's storage would be.
type memStorage struct {
	data, bad []byte
	failWrite bool
}

func (m *memStorage) Read() ([]byte, error) { return m.data, nil }

func (m *memStorage) Write(data []byte) error {
	if m.failWrite {
		return errors.New("storage full")
	}
	m.data = append([]byte(nil), data...)
	return nil
}

func (m *memStorage) SetAside() error {
	m.bad, m.data = m.data, nil
	return nil
}

func TestABookOnAStorageSurvivesReopening(t *testing.T) {
	s := &memStorage{}
	b, err := OpenStorage(s)
	if err != nil {
		t.Fatal(err)
	}
	b.Add("snake", Entry{Name: "ana", Score: 7})

	again, err := OpenStorage(s)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(again.Top("snake")); got != "ana" {
		t.Fatalf("reopened table = %q, want ana", got)
	}
}

// A storage holds the same bytes a records file does.
func TestAStorageHoldsTheFileFormat(t *testing.T) {
	s := &memStorage{}
	b, _ := OpenStorage(s)
	b.Add("snake", Entry{Name: "ana", Score: 7})
	want := "{\n  \"version\": 1,\n  \"games\": {\n    \"snake\": [\n      {\n        \"name\": \"ana\",\n        \"score\": 7\n      }\n    ]\n  }\n}\n"
	if string(s.data) != want {
		t.Fatalf("stored %q, want %q", s.data, want)
	}
}

func TestUnreadableStoredDataIsSetAside(t *testing.T) {
	s := &memStorage{data: []byte("{not json")}
	b, err := OpenStorage(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Top("snake")) != 0 || string(s.bad) != "{not json" {
		t.Fatalf("top %v, set aside %q", b.Top("snake"), s.bad)
	}
}

func TestAFailedStorageWriteIsReportedAndTheResultKept(t *testing.T) {
	s := &memStorage{failWrite: true}
	b, _ := OpenStorage(s)
	if _, err := b.Add("snake", Entry{Name: "ana", Score: 1}); err == nil {
		t.Fatal("a failed write must be reported")
	}
	if got := names(b.Top("snake")); got != "ana" {
		t.Fatalf("table after a failed write = %q, want ana", got)
	}
}

func TestSavesOnAStorageSurviveReopening(t *testing.T) {
	s := &memStorage{}
	saves, err := OpenSavesStorage(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := saves.Slot("hack").Store(map[string]int{"level": 2}); err != nil {
		t.Fatal(err)
	}
	again, _ := OpenSavesStorage(s)
	var got map[string]int
	if ok, _ := again.Slot("hack").Load(&got); !ok || got["level"] != 2 {
		t.Fatalf("reopened run = %v (%v)", got, ok)
	}
}
