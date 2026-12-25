package onvif

import (
	"bytes"
	"testing"

	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"
)

func TestEventsUseTheConfiguredLogger(t *testing.T) {
	var global, own bytes.Buffer
	oldGlobal, oldLog := zlog.Logger, log
	defer func() { zlog.Logger, log = oldGlobal, oldLog }()
	zlog.Logger = zerolog.New(&global)

	SetLogger(zerolog.New(&own).Level(zerolog.InfoLevel))
	ParseEvents(nil, nil, nil)
	if global.Len() != 0 || own.Len() != 0 {
		t.Fatalf("trace lines at level info: global %q, own %q", global.String(), own.String())
	}

	SetLogger(zerolog.New(&own).Level(zerolog.TraceLevel))
	ParseEvents(nil, nil, nil)
	if own.Len() == 0 {
		t.Fatal("no trace lines at level trace")
	}
}
