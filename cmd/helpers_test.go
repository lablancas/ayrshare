package cmd

import (
	"reflect"
	"testing"
)

func TestFirstNonEmpty(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want string
	}{
		{"all empty", []string{"", "", ""}, ""},
		{"first wins", []string{"a", "b"}, "a"},
		{"skips empty", []string{"", "b", "c"}, "b"},
		{"trims whitespace", []string{"  ", "\t", "val"}, "val"},
		{"single value", []string{"x"}, "x"},
		{"no args", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := firstNonEmpty(tt.in...)
			if got != tt.want {
				t.Errorf("firstNonEmpty(%v) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestParsePlatforms(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"empty string", "", nil},
		{"single", "twitter", []string{"twitter"}},
		{"multiple", "twitter,facebook,instagram", []string{"twitter", "facebook", "instagram"}},
		{"with spaces", " twitter , facebook ", []string{"twitter", "facebook"}},
		{"trailing comma", "twitter,", []string{"twitter"}},
		{"leading comma", ",twitter", []string{"twitter"}},
		{"only commas", ",,", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parsePlatforms(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parsePlatforms(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestBuildMap_StringFields(t *testing.T) {
	m := buildMap("name", "alice", "empty", "", "city", "nyc")
	if m["name"] != "alice" {
		t.Errorf("name = %v", m["name"])
	}
	if _, ok := m["empty"]; ok {
		t.Error("empty string should be omitted")
	}
	if m["city"] != "nyc" {
		t.Errorf("city = %v", m["city"])
	}
}

func TestBuildMap_BoolFields(t *testing.T) {
	m := buildMap("active", true, "deleted", false)
	if m["active"] != true {
		t.Errorf("active = %v", m["active"])
	}
	if _, ok := m["deleted"]; ok {
		t.Error("false bool should be omitted")
	}
}

func TestBuildMap_IntFields(t *testing.T) {
	m := buildMap("count", 5, "zero", 0)
	if m["count"] != 5 {
		t.Errorf("count = %v", m["count"])
	}
	if _, ok := m["zero"]; ok {
		t.Error("zero int should be omitted")
	}
}

func TestBuildMap_SliceFields(t *testing.T) {
	m := buildMap(
		"platforms", []string{"twitter", "facebook"},
		"empty", []string{},
		"nil", []string(nil),
	)
	got, ok := m["platforms"].([]string)
	if !ok || len(got) != 2 {
		t.Errorf("platforms = %v", m["platforms"])
	}
	if _, ok := m["empty"]; ok {
		t.Error("empty slice should be omitted")
	}
	if _, ok := m["nil"]; ok {
		t.Error("nil slice should be omitted")
	}
}

func TestBuildMap_OddPairs(t *testing.T) {
	m := buildMap("key", "val", "dangling")
	if m["key"] != "val" {
		t.Errorf("key = %v", m["key"])
	}
	if _, ok := m["dangling"]; ok {
		t.Error("dangling key with no value should be ignored")
	}
}

func TestBuildMap_NonStringKey(t *testing.T) {
	m := buildMap(42, "val")
	if len(m) != 0 {
		t.Error("non-string key should be skipped")
	}
}

func TestBuildMap_NilValue(t *testing.T) {
	m := buildMap("key", nil)
	if _, ok := m["key"]; ok {
		t.Error("nil value should be omitted")
	}
}
