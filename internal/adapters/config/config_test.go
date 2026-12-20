package config

import (
	"reflect"
	"testing"

	"github.com/go-viper/mapstructure/v2"
)

func TestStringToSliceHookFunc(t *testing.T) {
	decode := func(input map[string]any) ([]string, error) {
		var out struct {
			Tags []string `mapstructure:"tags"`
		}
		decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			DecodeHook: mapstructure.ComposeDecodeHookFunc(StringToSliceHookFunc()),
			Result:     &out,
		})
		if err != nil {
			t.Fatalf("failed to create decoder: %v", err)
		}
		if err := decoder.Decode(input); err != nil {
			return nil, err
		}
		return out.Tags, nil
	}

	t.Run("comma separated", func(t *testing.T) {
		got, err := decode(map[string]any{"tags": "a, b ,c"})
		if err != nil {
			t.Fatalf("decode returned error: %v", err)
		}
		want := []string{"a", "b", "c"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("empty string", func(t *testing.T) {
		got, err := decode(map[string]any{"tags": ""})
		if err != nil {
			t.Fatalf("decode returned error: %v", err)
		}
		if len(got) != 0 {
			t.Errorf("got %v, want empty slice", got)
		}
	})

	t.Run("single item", func(t *testing.T) {
		got, err := decode(map[string]any{"tags": "only"})
		if err != nil {
			t.Fatalf("decode returned error: %v", err)
		}
		want := []string{"only"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("already a slice passthrough", func(t *testing.T) {
		got, err := decode(map[string]any{"tags": []string{"x", "y"}})
		if err != nil {
			t.Fatalf("decode returned error: %v", err)
		}
		want := []string{"x", "y"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}

func TestAIEnabledConfig(t *testing.T) {
	t.Setenv("AI_ENABLED", "")
	cfg, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}
	if cfg.AI.Enabled {
		t.Errorf("expected AI.Enabled to default to false, got true")
	}

	t.Setenv("AI_ENABLED", "true")
	cfg, err = New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}
	if !cfg.AI.Enabled {
		t.Errorf("expected AI.Enabled to be true when AI_ENABLED=true")
	}
}
