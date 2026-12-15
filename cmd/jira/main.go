package main

import (
	"os"
	"path/filepath"
	"reflect"

	"github.com/coryb/figtree"
	"github.com/coryb/oreo"

	"github.com/hendrikiseke1979/jira/jiracli"
	"github.com/hendrikiseke1979/jira/jiracmd"
	"gopkg.in/coryb/yaml.v2"
	"gopkg.in/op/go-logging.v1"
)

type oreoLogger struct {
	logger *logging.Logger
}

var log = logging.MustGetLogger("jira")

func (ol *oreoLogger) Printf(format string, args ...interface{}) {
	ol.logger.Debugf(format, args...)
}

func main() {
	defer jiracli.HandleExit()

	jiracli.InitLogging()

	configDir := jiracli.ConfigDir()

	yaml.UseMapType(reflect.TypeOf(map[string]interface{}{}))
	defer yaml.RestoreMapType()

	fig := figtree.NewFigTree(
		figtree.WithHome(jiracli.Homedir()),
		figtree.WithEnvPrefix("JIRA"),
		figtree.WithConfigDir(configDir),
	)

	// Directories needed for the config/cookie files are created lazily
	// by figtree/oreo when they are actually written to, so there is no
	// need to create them eagerly on every invocation (e.g. during
	// --completion-bash, which never touches either file).
	o := oreo.New().WithCookieFile(filepath.Join(jiracli.Homedir(), configDir, "cookies.js")).WithLogger(&oreoLogger{log})

	jiracmd.RegisterAllCommands()

	app := jiracli.CommandLine(fig, o)
	jiracli.ParseCommandLine(app, os.Args[1:])
}
