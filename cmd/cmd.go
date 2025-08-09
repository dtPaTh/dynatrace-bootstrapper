package cmd

import (
	"fmt"
	"os"

	"github.com/Dynatrace/dynatrace-bootstrapper/cmd/configure"
	"github.com/Dynatrace/dynatrace-bootstrapper/cmd/move"
	"github.com/Dynatrace/dynatrace-bootstrapper/pkg/version"
	"github.com/Dynatrace/dynatrace-bootstrapper/cmd/keepalive"
	upd "github.com/Dynatrace/dynatrace-bootstrapper/cmd/update"

	"github.com/go-logr/logr"
	"github.com/go-logr/zapr"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	Use = "dynatrace-bootstrapper"

	SourceFolderFlag   = "source"
	TargetFolderFlag   = "target"
	UpdateFlag 		   = "update"
	DebugFlag          = "debug"
	SuppressErrorsFlag = "suppress-error"
	KeepAliveFlag      = "keep-alive"
)

func New(fs afero.Fs) *cobra.Command {
	cmd := &cobra.Command{
		Use:                Use,
		RunE:               run(fs),
		FParseErrWhitelist: cobra.FParseErrWhitelist{UnknownFlags: true},
		Version:            version.Version,
		Short:              fmt.Sprintf("%s version %s", version.AppName, version.Version),
	}

	AddFlags(cmd)
	move.AddFlags(cmd)
	configure.AddFlags(cmd)

	return cmd
}

var (
	log                 logr.Logger
	isDebug             bool
	areErrorsSuppressed bool
	keepAlive           bool

	sourceFolder 		string
	targetFolder 		string
	update 				bool
)

func AddFlags(cmd *cobra.Command) {
	cmd.PersistentFlags().StringVar(&sourceFolder, SourceFolderFlag, "", "Base path where to copy the codemodule FROM.")
	_ = cmd.MarkPersistentFlagRequired(SourceFolderFlag)

	cmd.PersistentFlags().StringVar(&targetFolder, TargetFolderFlag, "", "Base path where to copy the codemodule TO.")
	_ = cmd.MarkPersistentFlagRequired(TargetFolderFlag)

	cmd.PersistentFlags().BoolVar(&update, UpdateFlag, false, "(Optional) Ensures version aware update if using persistant storage.")
	
	cmd.PersistentFlags().BoolVar(&isDebug, DebugFlag, false, "(Optional) Enables debug logs.")

	cmd.PersistentFlags().Lookup(DebugFlag).NoOptDefVal = "true"

	cmd.PersistentFlags().BoolVar(&areErrorsSuppressed, SuppressErrorsFlag, false, "(Optional) Always return exit code 0, even on error")

	cmd.PersistentFlags().Lookup(SuppressErrorsFlag).NoOptDefVal = "true"

	cmd.PersistentFlags().BoolVar(&keepAlive, KeepAliveFlag, false, "(Optional) Prevents the process from exiting.")
	
}

func run(fs afero.Fs) func(cmd *cobra.Command, _ []string) error {
	return func(_ *cobra.Command, _ []string) error {
		setupLogger()

		if isDebug {
			log.Info("debug logs enabled")
		}

		version.Print(log)

		aferoFs := afero.Afero{
			Fs: fs,
		}

		executeMove:=true
		if update {
			updateable,err:=upd.CheckUpdate(log,aferoFs,sourceFolder,targetFolder)
			if err != nil {
				return err
			}
			executeMove = updateable
			if executeMove {
				targetFolder = upd.GetVersionTargetDirectory()
				log.Info("Continue update copying files to: "+targetFolder);
			}
		} 

		if executeMove {
			err := move.Execute(log, aferoFs, sourceFolder, targetFolder)
			if err != nil {
				if areErrorsSuppressed {
					log.Error(err, "error during moving, the error was suppressed")

					return nil
				}

				log.Error(err, "error during configuration")

				return err
			}

			err = configure.SetupOneAgent(log, aferoFs, targetFolder)
			if err != nil {
				if areErrorsSuppressed {
					log.Error(err, "error during oneagent setup, the error was suppressed")

					return nil
				}

				log.Error(err, "error during configuration")

				return err
			}

			err = configure.EnrichWithMetadata(log, aferoFs)
			if err != nil {
				if areErrorsSuppressed {
					log.Error(err, "error during enrichment, the error was suppressed")

					return nil
				}

				log.Error(err, "error during enrichment")

				return err
			}

			if (update) {
				return upd.CreateCurrentVersionSymlink(log,aferoFs)
			}
		}

		if keepAlive {
			stopChan := make(chan struct{})
			keepalive.KeepAlive(log, stopChan)
		}

		return nil
	}
}

func setupLogger() {
	config := zap.NewProductionEncoderConfig()
	config.EncodeTime = zapcore.ISO8601TimeEncoder
	config.StacktraceKey = "stacktrace"

	logLevel := zapcore.InfoLevel
	if isDebug {
		// zap's debug level is -1, however this is not a valid value for the logr.Logger, so we have to overrule it.
		// use log.V(1).Info to create debug logs.
		logLevel = zap.DebugLevel
	}

	zapLog := zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(config), os.Stdout, logLevel))

	log = zapr.NewLogger(zapLog)
}
