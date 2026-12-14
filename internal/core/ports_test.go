package core

import (
	"errors"
	"reflect"
	"testing"
)

type errTests struct{ err error }

func (e errTests) Tests() ([]Test, error) { return nil, e.err }

// Spec: 002/FR-009
func TestTestSourcesMergesAndSorts(t *testing.T) {
	dotnet := fakeTests{tests: []Test{
		{Name: "App.Tests.B", Links: []Link{{Raw: "001/FR-002"}}},
		{Name: "Shared.Name", Links: []Link{{Raw: "001/FR-003"}}, Where: Location{Path: "a.cs"}},
	}}
	golang := fakeTests{tests: []Test{
		{Name: "example.com/app.TestA", Links: []Link{{Raw: "001/FR-001"}}},
		{Name: "Shared.Name", Links: []Link{{Raw: "001/FR-001"}, {Raw: "001/FR-003"}}, Where: Location{Path: "b_test.go"}},
	}}
	got, err := TestSources{dotnet, golang}.Tests()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tc := range got {
		names = append(names, tc.Name)
	}
	if want := []string{"App.Tests.B", "Shared.Name", "example.com/app.TestA"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
	shared := got[1]
	if shared.Where.Path != "a.cs" {
		t.Errorf("merged test keeps the first location, got %v", shared.Where)
	}
	if len(shared.Links) != 2 || shared.Links[0].Raw != "001/FR-001" || shared.Links[1].Raw != "001/FR-003" {
		t.Errorf("merged links = %+v, want 001/FR-001, 001/FR-003", shared.Links)
	}
}

// Spec: 002/FR-009
func TestTestSourcesStopsAtFirstError(t *testing.T) {
	boom := errors.New("boom")
	if _, err := (TestSources{errTests{boom}, fakeTests{}}).Tests(); !errors.Is(err, boom) {
		t.Errorf("err = %v, want %v", err, boom)
	}
	got, err := TestSources{}.Tests()
	if err != nil || len(got) != 0 {
		t.Errorf("empty TestSources = %v, %v; want no tests", got, err)
	}
}
