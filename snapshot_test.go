package jety

import (
	"reflect"
	"testing"
)

func TestSnapshotsPreserveNilAndEmptyCollections(t *testing.T) {
	for _, value := range []any{
		map[string]any(nil), map[string]any{},
		[]any(nil), []any{},
		[]string(nil), []string{},
		[]int(nil), []int{},
		map[string][]any{"nil": nil, "empty": {}},
		[]any{map[string]any(nil), []any(nil)},
	} {
		t.Run(reflect.TypeOf(value).String(), func(t *testing.T) {
			manager := NewConfigManager()
			manager.Set("section", map[string]any{"value": value})
			settings := manager.AllSettings()["section"].(map[string]any)
			if !reflect.DeepEqual(settings["value"], value) {
				t.Errorf("AllSettings value = %#v, want %#v", settings["value"], value)
			}
			section := manager.GetStringMap("section")
			if !reflect.DeepEqual(section["value"], value) {
				t.Errorf("GetStringMap value = %#v, want %#v", section["value"], value)
			}
			var decoded struct{ Section struct{ Value any } }
			if err := manager.Unmarshal(&decoded); err != nil {
				t.Fatal(err)
			}
			original := reflect.ValueOf(value)
			if original.IsNil() && decoded.Section.Value != nil {
				t.Errorf("Unmarshal value = %#v, want nil for null collection", decoded.Section.Value)
			}
		})
	}
}
