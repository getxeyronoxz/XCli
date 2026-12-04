package theme

import (
	"reflect"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/getxeyronoxz/XCli/internal/config"
)

type jsonTheme struct {
	BaseTheme
}

func normalizeColorName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func adaptiveColor(raw any) *lipgloss.AdaptiveColor {
	switch value := raw.(type) {
	case string:
		return &lipgloss.AdaptiveColor{Dark: value, Light: value}
	case map[string]any:
		dark, _ := value["dark"].(string)
		light, _ := value["light"].(string)
		if dark == "" {
			dark, _ = value["Dark"].(string)
		}
		if light == "" {
			light, _ = value["Light"].(string)
		}
		if dark != "" || light != "" {
			return &lipgloss.AdaptiveColor{Dark: dark, Light: light}
		}
	}
	return nil
}

// LoadCustomThemes registers palettes defined in the config under customThemes.
func LoadCustomThemes() {
	cfg := config.Get()
	if cfg == nil {
		return
	}
	for name, colors := range cfg.CustomThemes {
		custom := &jsonTheme{}
		fields := reflect.ValueOf(&custom.BaseTheme).Elem()
		typeOfFields := fields.Type()
		for key, raw := range colors {
			needle := normalizeColorName(key)
			for i := 0; i < fields.NumField(); i++ {
				field := fields.Field(i)
				if !field.CanSet() {
					continue
				}
				fieldName := strings.TrimSuffix(typeOfFields.Field(i).Name, "Color")
				if normalizeColorName(fieldName) != needle {
					continue
				}
				color := adaptiveColor(raw)
				if color != nil {
					field.Set(reflect.ValueOf(*color))
				}
				break
			}
		}
		RegisterTheme(name, custom)
	}
}
