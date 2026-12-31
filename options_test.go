package properties_test

import (
	"testing"
	"time"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/properties"
)

func TestOptions_basic(t *testing.T) {
	opt := &properties.Options{}

	fn := properties.WithTagName("config")
	fn(opt)

	assert.Eq(t, "config", opt.TagName)
}

func TestOptions_InlineComment(t *testing.T) {
	text := `
key = value # inline comments
key2 = value2 // inline comments
key3 = value3
`

	p := properties.NewParser()
	err := p.Parse(text)
	assert.NoErr(t, err)
	assert.Eq(t, "value # inline comments", p.Str("key"))

	p = properties.NewParser(func(opts *properties.Options) {
		opts.InlineComment = true
	})
	err = p.Parse(text)
	assert.NoErr(t, err)
	assert.Eq(t, "value", p.Str("key"))
}

func TestParseTime(t *testing.T) {
	text := `
// properties string
name = inhere
age = 200
expire = 3s
`

	type MyConf struct {
		Name   string        `properties:"name"`
		Age    int           `properties:"age"`
		Expire time.Duration `properties:"expire"`
	}

	p, err := properties.Parse(text, properties.ParseTime)
	assert.NoErr(t, err)

	cfg := &MyConf{}
	err = p.MapStruct("", cfg)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", cfg.Name)
	assert.Eq(t, 3*time.Second, cfg.Expire)

	err = p.MapStruct("not-found", cfg)
	assert.Err(t, err)
}

func TestParseTime_durationFormats(t *testing.T) {
	tests := map[string]time.Duration{
		"8s":    8 * time.Second,
		"9s":    9 * time.Second,
		"90m":   90 * time.Minute,
		"0.5s":  500 * time.Millisecond,
		"-3s":   -3 * time.Second,
		"1h30m": 90 * time.Minute,
		"100":   100,
	}

	for value, want := range tests {
		var cfg struct {
			Expire time.Duration `properties:"expire"`
		}
		err := properties.NewParser(properties.ParseTime).Unmarshal([]byte("expire = "+value), &cfg)
		assert.NoErr(t, err, "value: "+value)
		assert.Eq(t, want, cfg.Expire, "value: "+value)
	}
}

func TestOptions_BeforeCollect(t *testing.T) {
	text := `
// properties string
name = inhere
age = 200
expire = 3s
`

	type MyConf struct {
		Name   string        `properties:"name"`
		Age    int           `properties:"age"`
		Expire time.Duration `properties:"expire"`
	}

	// tests Unmarshal, BeforeCollect
	p := properties.NewParser(properties.ParseTime, func(opts *properties.Options) {
		opts.BeforeCollect = func(name string, val any) any {
			if name == "name" {
				return strutil.Upper(val.(string))
			}
			return val
		}
	})

	cfg := &MyConf{}
	err := p.Unmarshal([]byte(text), cfg)
	assert.NoErr(t, err)
	assert.Eq(t, "INHERE", cfg.Name)
	assert.Eq(t, 3*time.Second, cfg.Expire)

}

func TestBeforeCollectNamedString(t *testing.T) {
	type setting string
	p := properties.NewParser(properties.ParseTime, func(opts *properties.Options) {
		opts.BeforeCollect = func(_ string, val any) any {
			return setting(val.(string))
		}
	})

	var cfg struct {
		Name   any           `properties:"name"`
		Expire time.Duration `properties:"expire"`
	}
	err := p.Unmarshal([]byte("name = worker\nexpire = 3s"), &cfg)
	assert.NoErr(t, err)
	assert.Eq(t, setting("worker"), cfg.Name)
	assert.Eq(t, 3*time.Second, cfg.Expire)
}
