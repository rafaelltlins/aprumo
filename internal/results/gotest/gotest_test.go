package gotest

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

type row struct {
	Name    string
	Outcome core.Outcome
}

func readFile(t *testing.T, name string) ([]core.TestResult, error) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	text, err := core.DecodeText(data)
	if err != nil {
		t.Fatal(err)
	}
	return Read("TestResults/"+name, text)
}

func rows(t *testing.T, res []core.TestResult) []row {
	t.Helper()
	var out []row
	for _, r := range res {
		out = append(out, row{r.Name, r.Outcome})
	}
	return out
}

const pkg = "example.com/app/name."

// Spec: 002/FR-006
// Spec: 002/FR-007
func TestReadOutcomes(t *testing.T) {
	tests := []struct {
		file string
		want []row
	}{
		{"passing.json", []row{{pkg + "TestRejectsEmpty", core.OutcomePassed}}},
		{"subtests.json", []row{
			{pkg + "TestParse", core.OutcomeFailed}, // TestParse/empty
			{pkg + "TestParse", core.OutcomePassed}, // TestParse/spaces
			{pkg + "TestParse", core.OutcomeFailed},
			{pkg + "TestTrim", core.OutcomeSkipped}, // TestTrim/windows
			{pkg + "TestTrim", core.OutcomePassed},
		}},
		// A panic ended the run: neither the test nor its subtest finished.
		{"unfinished.json", []row{
			{pkg + "TestPanics", core.OutcomeOther},
			{pkg + "TestPanics", core.OutcomeOther},
		}},
		// Plain-text lines are ignored.
		{"mixed-text.json", []row{{pkg + "TestA", core.OutcomePassed}}},
		// Build and package events carry no test.
		{"package-only.json", nil},
		{"bom.json", []row{{pkg + "TestA", core.OutcomePassed}}},
	}
	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			res, err := readFile(t, tc.file)
			if err != nil {
				t.Fatal(err)
			}
			if got := rows(t, res); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("rows = %v, want %v", got, tc.want)
			}
			for _, r := range res {
				if r.Source != (core.Location{Path: "TestResults/" + tc.file}) {
					t.Errorf("Source = %v", r.Source)
				}
			}
		})
	}
	// The aggregate is what the rules see: any failed, skipped or unfinished part fails the test.
	res, _ := readFile(t, "subtests.json")
	agg := core.AggregateOutcomes(res)
	if agg[pkg+"TestParse"] || agg[pkg+"TestTrim"] {
		t.Errorf("aggregate = %v, want TestParse and TestTrim not passed", agg)
	}
}

// Spec: 002/FR-006
// Spec: 002/FR-013
func TestReadCorruptLine(t *testing.T) {
	_, err := readFile(t, "corrupt.json")
	if err == nil || !strings.HasPrefix(err.Error(), "TestResults/corrupt.json:2: ") {
		t.Errorf("err = %v, want TestResults/corrupt.json:2: …", err)
	}
}

// Spec: 002/FR-006
func TestReadEncodings(t *testing.T) {
	stream := `{"Action":"run","Package":"example.com/app/name","Test":"TestA"}` + "\r\n" +
		`{"Action":"pass","Package":"example.com/app/name","Test":"TestA"}` + "\r\n"
	utf16 := []byte{0xFF, 0xFE}
	for _, r := range stream {
		utf16 = append(utf16, byte(r), 0)
	}
	for name, data := range map[string][]byte{"crlf": []byte(stream), "utf-16": utf16} {
		text, err := core.DecodeText(data)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Read("x.json", text)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := rows(t, res); !reflect.DeepEqual(got, []row{{pkg + "TestA", core.OutcomePassed}}) {
			t.Errorf("%s: rows = %v", name, got)
		}
	}
}

// Spec: 002/FR-008
func TestSniff(t *testing.T) {
	tests := []struct {
		name, text string
		want       Kind
	}{
		{"stream", "{\"Action\":\"start\",\"Package\":\"p\"}\n", Stream},
		{"text before the stream", "go: downloading x\n{\"Action\":\"run\"}\n", Stream},
		{"empty", "", NoEvents},
		{"plain text", "FAIL\n", NoEvents},
		{"settings on one line", "{\"editor\":\"vim\"}\n", Other},
		{"pretty-printed settings", "{\n  \"editor\": \"vim\"\n}\n", Other},
		{"array", "[1, 2]\n", Other},
	}
	for _, tc := range tests {
		got, err := Sniff("x.json", tc.text)
		if err != nil || got != tc.want {
			t.Errorf("%s: Sniff = %v, %v; want %v", tc.name, got, err, tc.want)
		}
	}
	if _, err := Sniff("TestResults/x.json", "{\"Action\":\"run\"\n"); err == nil || !strings.HasPrefix(err.Error(), "TestResults/x.json:1: ") {
		t.Errorf("corrupt first line: err = %v, want TestResults/x.json:1: …", err)
	}
}
