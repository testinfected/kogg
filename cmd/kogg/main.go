// Command kogg runs the Kogg manager, an Open Application Model
// runtime for Kubernetes.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/application"
	"github.com/testinfected/kogg/internal/logging"
	"github.com/testinfected/kogg/internal/scheme"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr, ctrl.GetConfig)
	switch {
	case errors.Is(err, errUsage):
		os.Exit(2)
	case err != nil:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// errUsage reports invalid command-line arguments, which the flag package
// has already printed with the usage.
var errUsage = errors.New("invalid command-line arguments")

type options struct {
	version     bool
	logFormat   logging.Format
	logLevel    logging.Level
	healthAddr  string
	metricsAddr string
	leaderElect bool
}

func parse(args []string, out io.Writer) (options, error) {
	o := options{logFormat: logging.FormatAuto, logLevel: logging.LevelInfo}
	flags := flag.NewFlagSet("kogg", flag.ContinueOnError)
	flags.SetOutput(out)
	flags.BoolVar(&o.version, "version", false, "print the version and exit")
	flags.Var(&o.logFormat, "log-format", "log `format`: auto (text on a terminal, JSON otherwise), json or text")
	flags.Var(&o.logLevel, "log-level", "lowest `level` logged: debug, info, warn or error")
	flags.StringVar(&o.healthAddr, "health-probe-bind-address", ":8081", "`address` of the /healthz and /readyz endpoints")
	flags.StringVar(&o.metricsAddr, "metrics-bind-address", ":8080", "`address` of the /metrics endpoint, or 0 to disable it")
	flags.BoolVar(&o.leaderElect, "leader-elect", false, "elect a leader among the replicas of the manager, so only one reconciles")
	return o, flags.Parse(args)
}

// run starts the manager and blocks until ctx is done. With --version, it
// prints the version and returns.
func run(ctx context.Context, args []string, stdout, stderr io.Writer, config func() (*rest.Config, error)) error {
	o, err := parse(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return errUsage
	}

	v := currentVersion()
	if o.version {
		_, err := fmt.Fprintln(stdout, v)
		return err
	}

	logger, err := logging.New(stderr, o.logFormat, o.logLevel)
	if err != nil {
		return err
	}
	ctrl.SetLogger(logger)
	klog.SetLogger(logger)

	cfg, err := config()
	if err != nil {
		return fmt.Errorf("failed to load the Kubernetes configuration: %w", err)
	}
	scheme, err := scheme.New()
	if err != nil {
		return err
	}
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:                 scheme,
		Cache:                  application.CacheOptions(),
		Logger:                 logger,
		HealthProbeBindAddress: o.healthAddr,
		Metrics:                metricsserver.Options{BindAddress: o.metricsAddr},
		LeaderElection:         o.leaderElect,
		LeaderElectionID:       "manager." + v1alpha1.Group,
		// Safe as the program ends once the manager stops: a new replica takes
		// over at once, rather than when the lease expires
		LeaderElectionReleaseOnCancel: true,
	})
	if err != nil {
		return fmt.Errorf("failed to create the manager: %w", err)
	}
	if err := application.NewReconciler(mgr).SetupWithManager(mgr); err != nil {
		return fmt.Errorf("failed to set up the Application controller: %w", err)
	}
	if err := mgr.AddHealthzCheck("ping", healthz.Ping); err != nil {
		return err
	}
	if err := mgr.AddReadyzCheck("ping", healthz.Ping); err != nil {
		return err
	}

	logger.Info("Started Kogg", "version", v.Version, "commit", v.Commit, "modified", v.Modified)
	if err := mgr.Start(ctx); err != nil {
		return fmt.Errorf("failed to run the manager: %w", err)
	}
	logger.Info("Stopped Kogg")
	return nil
}
