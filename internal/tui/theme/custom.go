package theme

import (
	"image/color"
	"reflect"
	"strings"

	"github.com/getxeyronoxz/xcli/internal/config"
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

func adaptiveColor(raw any) (color.Color, bool) {
	switch value := raw.(type) {
	case string:
		return Adaptive(value, value), true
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
			return Adaptive(dark, light), true
		}
	}
	return color.Color(nil), false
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
				color, ok := adaptiveColor(raw)
				if ok {
					field.Set(reflect.ValueOf(color))
				}
				break
			}
		}
		RegisterTheme(name, custom)
	}
}
