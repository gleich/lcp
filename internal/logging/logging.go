package logging

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var output = &deferredWriter{w: os.Stderr}

// Logger writes to the output set by Configure, so loggers derived from it at package init time
// still pick up the configuration done later in main.
var Logger = zerolog.New(output).With().Timestamp().Logger()

type deferredWriter struct {
	w io.Writer
}

func (d *deferredWriter) Write(p []byte) (int, error) {
	return d.w.Write(p)
}

func Configure(structured bool) {
	if structured {
		output.w = logfmtWriter()
	} else {
		ny, err := time.LoadLocation("America/New_York")
		if err != nil {
			log.Fatal().Err(err).Msg("failed to load new york timezone")
		}
		output.w = zerolog.ConsoleWriter{
			Out:          os.Stderr,
			TimeFormat:   "01/02 03:04:05 PM MST",
			TimeLocation: ny,
		}
	}
	log.Logger = Logger
}

// logfmtWriter renders logs as logfmt (key=value pairs) for structured logging
// consumers like Loki and Grafana. zerolog's field writer already emits the
// contextual fields as logfmt, so only the timestamp, level, and message parts
// need to be keyed.
func logfmtWriter() zerolog.ConsoleWriter {
	return zerolog.ConsoleWriter{
		Out:     os.Stderr,
		NoColor: true,
		PartsOrder: []string{
			zerolog.TimestampFieldName,
			zerolog.LevelFieldName,
			zerolog.MessageFieldName,
		},
		FormatTimestamp: func(i any) string { return fmt.Sprintf("time=%v", i) },
		FormatLevel:     func(i any) string { return fmt.Sprintf("level=%v", i) },
		FormatMessage: func(i any) string {
			if i == nil {
				return ""
			}
			return fmt.Sprintf("msg=%q", i)
		},
	}
}
