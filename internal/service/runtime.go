package service

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/abatement"
	"github.com/wyw14/cry-133/internal/chamber"
	cleaning "github.com/wyw14/cry-133/internal/clean"
	"github.com/wyw14/cry-133/internal/endpoint"
	"github.com/wyw14/cry-133/internal/gas"
	"github.com/wyw14/cry-133/internal/journal"
	"github.com/wyw14/cry-133/internal/lot"
	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/rf"
	"github.com/wyw14/cry-133/internal/sensor"
	"github.com/wyw14/cry-133/internal/vacuum"
	"github.com/wyw14/cry-133/internal/wafer"
)

type Config struct {
	DataDir           string
	Chambers          []string
	AbatementCapacity int
	RecentEvents      int
	SensorBuffer      int
	PulsePeriod       time.Duration
}

func DefaultConfig(dataDir string) Config {
	return Config{
		DataDir:           dataDir,
		Chambers:          []string{"etch-a", "etch-b", "etch-c"},
		AbatementCapacity: 100,
		RecentEvents:      256,
		SensorBuffer:      512,
		PulsePeriod:       20 * time.Millisecond,
	}
}

func (config Config) Validate() error {
	var failures []error
	if config.DataDir == "" {
		failures = append(failures, errors.New("data directory is required"))
	}
	if len(config.Chambers) == 0 {
		failures = append(failures, errors.New("at least one chamber is required"))
	}
	if config.AbatementCapacity <= 0 || config.RecentEvents <= 0 || config.SensorBuffer <= 0 {
		failures = append(failures, errors.New("runtime capacities must be positive"))
	}
	if config.PulsePeriod <= 0 {
		failures = append(failures, errors.New("pulse period must be positive"))
	}
	return errors.Join(failures...)
}

type Runtime struct {
	mu              sync.RWMutex
	clock           model.Clock
	journal         *journal.Store
	snapshots       *journal.SnapshotStore
	recorder        *journal.Recorder
	recipes         *lot.RecipeBook
	lots            *lot.Manager
	lotRecovery     *lot.Recovery
	chambers        *chamber.Coordinator
	chamberRegistry *chamber.Registry
	sensors         *sensor.Receiver
	sensorRecovery  *sensor.Recovery
	vacuum          *vacuum.Coordinator
	vacuumSampler   *vacuum.Sampler
	vacuumRecovery  *vacuum.Recovery
	wafers          *wafer.Transfer
	waferRegistry   *wafer.Registry
	release         *wafer.Release
	gas             *gas.Coordinator
	manifold        *gas.Manifold
	gasMonitor      *gas.FlowMonitor
	gasSteps        *gas.StepBook
	gasRecovery     *gas.Recovery
	rfController    *rf.Controller
	rfIgnition      *rf.Ignition
	rfRunner        *rf.CycleRunner
	rfRecovery      *rf.Recovery
	abatement       *abatement.Coordinator
	plasmaGate      *abatement.PlasmaGate
	endpoint        *endpoint.Coordinator
	detector        *endpoint.Detector
	baselines       *endpoint.Baselines
	clean           *cleaning.Coordinator
	cleanBaselines  *cleaning.BaselineCoordinator
	incidents       []model.Incident
	startedAt       time.Time
}

func New(config Config) (*Runtime, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	clock := model.SystemClock{}
	store, err := journal.Open(filepath.Join(config.DataDir, "events.jsonl"))
	if err != nil {
		return nil, err
	}
	snapshots, err := journal.NewSnapshotStore(filepath.Join(config.DataDir, "snapshots"))
	if err != nil {
		return nil, err
	}
	recorder, err := journal.NewRecorder(store, clock, config.RecentEvents)
	if err != nil {
		return nil, err
	}
	recipes := lot.NewRecipeBook()
	if err := recipes.Put(lot.DefaultRecipe()); err != nil {
		return nil, err
	}
	lots, err := lot.NewManager(clock, recorder, recipes)
	if err != nil {
		return nil, err
	}
	lotRecovery, err := lot.NewRecovery(lots)
	if err != nil {
		return nil, err
	}
	chamberRegistry, err := chamber.NewRegistry(clock, config.Chambers...)
	if err != nil {
		return nil, err
	}
	chambers, err := chamber.NewCoordinator(chamberRegistry)
	if err != nil {
		return nil, err
	}
	sensorBuffer, err := sensor.NewBuffer(config.SensorBuffer)
	if err != nil {
		return nil, err
	}
	sensors, err := sensor.NewReceiver(clock, sensorBuffer)
	if err != nil {
		return nil, err
	}
	sensorRecovery, err := sensor.NewRecovery(sensors)
	if err != nil {
		return nil, err
	}
	vacuumController, err := vacuum.NewController(clock)
	if err != nil {
		return nil, err
	}
	vacuumCoordinator, err := vacuum.NewCoordinator(vacuumController, chambers)
	if err != nil {
		return nil, err
	}
	vacuumRecovery, err := vacuum.NewRecovery(vacuumController)
	if err != nil {
		return nil, err
	}
	vacuumSampler, err := vacuum.NewSampler(sensors, vacuumCoordinator, 2*time.Second)
	if err != nil {
		return nil, err
	}
	waferRegistry, err := wafer.NewRegistry(clock)
	if err != nil {
		return nil, err
	}
	waferTransfer, err := wafer.NewTransfer(waferRegistry)
	if err != nil {
		return nil, err
	}
	release, err := wafer.NewRelease(waferRegistry)
	if err != nil {
		return nil, err
	}
	rfController, err := rf.NewController(clock)
	if err != nil {
		return nil, err
	}
	rfIgnition, err := rf.NewIgnition(rfController, chambers)
	if err != nil {
		return nil, err
	}
	rfRecovery, err := rf.NewRecovery(rfController)
	if err != nil {
		return nil, err
	}
	pool, err := abatement.NewPool(clock, config.AbatementCapacity)
	if err != nil {
		return nil, err
	}
	abatementCoordinator, err := abatement.NewCoordinator(pool, chambers)
	if err != nil {
		return nil, err
	}
	manifold, err := gas.NewManifold(clock,
		gas.Line{ID: "cf4-main", Gas: "CF4", Generation: 1},
		gas.Line{ID: "chf3-main", Gas: "CHF3", Generation: 1},
		gas.Line{ID: "o2-main", Gas: "O2", Generation: 1},
	)
	if err != nil {
		return nil, err
	}
	gasCoordinator, err := gas.NewCoordinator(manifold, abatementCoordinator)
	if err != nil {
		return nil, err
	}
	gasMonitor, err := gas.NewFlowMonitor(sensors, chambers, clock)
	if err != nil {
		return nil, err
	}
	gasSteps := gas.NewStepBook()
	gasRecovery, err := gas.NewRecovery(manifold, gasCoordinator, gasSteps)
	if err != nil {
		return nil, err
	}
	pulseWorker, err := rf.NewPulseWorker(rfController, config.PulsePeriod)
	if err != nil {
		return nil, err
	}
	rfRunner, err := rf.NewCycleRunner(pulseWorker, gasCoordinator)
	if err != nil {
		return nil, err
	}
	plasmaGate, err := abatement.NewPlasmaGate(abatementCoordinator, rfIgnition)
	if err != nil {
		return nil, err
	}
	endpointCoordinator, err := endpoint.NewCoordinator(recorder, release, chambers, rfIgnition)
	if err != nil {
		return nil, err
	}
	baselines := endpoint.NewBaselines()
	detector, err := endpoint.NewDetector(endpointCoordinator, baselines, sensors)
	if err != nil {
		return nil, err
	}
	cleanRegistry, err := cleaning.NewRegistry(clock, config.Chambers...)
	if err != nil {
		return nil, err
	}
	cleanCoordinator, err := cleaning.NewCoordinator(cleanRegistry, detector, clock)
	if err != nil {
		return nil, err
	}
	cleanBaselines, err := cleaning.NewBaselineCoordinator(cleanCoordinator, baselines, clock)
	if err != nil {
		return nil, err
	}
	runtime := &Runtime{
		clock:           clock,
		journal:         store,
		snapshots:       snapshots,
		recorder:        recorder,
		recipes:         recipes,
		lots:            lots,
		lotRecovery:     lotRecovery,
		chambers:        chambers,
		chamberRegistry: chamberRegistry,
		sensors:         sensors,
		sensorRecovery:  sensorRecovery,
		vacuum:          vacuumCoordinator,
		vacuumSampler:   vacuumSampler,
		vacuumRecovery:  vacuumRecovery,
		wafers:          waferTransfer,
		waferRegistry:   waferRegistry,
		release:         release,
		gas:             gasCoordinator,
		manifold:        manifold,
		gasMonitor:      gasMonitor,
		gasSteps:        gasSteps,
		gasRecovery:     gasRecovery,
		rfController:    rfController,
		rfIgnition:      rfIgnition,
		rfRunner:        rfRunner,
		rfRecovery:      rfRecovery,
		abatement:       abatementCoordinator,
		plasmaGate:      plasmaGate,
		endpoint:        endpointCoordinator,
		detector:        detector,
		baselines:       baselines,
		clean:           cleanCoordinator,
		cleanBaselines:  cleanBaselines,
		startedAt:       clock.Now(),
	}
	if err := runtime.restore(); err != nil {
		return nil, err
	}
	return runtime, nil
}

func (runtime *Runtime) restore() error {
	plan, err := journal.Plan(runtime.journal)
	if err != nil {
		return err
	}
	if _, err := runtime.lotRecovery.Replay(runtime.journal); err != nil {
		return fmt.Errorf("replay runtime journal: %w", err)
	}
	for _, event := range plan.Events {
		if err := (journal.MultiProjection{runtime.gasRecovery, runtime.sensorRecovery, runtime.vacuumRecovery}).Apply(event); err != nil {
			return fmt.Errorf("replay equipment event %d: %w", event.Sequence, err)
		}
	}
	return nil
}

func (runtime *Runtime) Healthy() error {
	if runtime.clock.Now().Before(runtime.startedAt) {
		return errors.New("runtime clock moved before startup")
	}
	if runtime.journal.Path() == "" || len(runtime.chambers.States()) == 0 {
		return errors.New("runtime dependencies are unavailable")
	}
	return nil
}

func (runtime *Runtime) Uptime() time.Duration {
	return runtime.clock.Now().Sub(runtime.startedAt)
}

func (runtime *Runtime) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errors.New("shutdown context is required")
	}
	snapshot := RuntimeSnapshot{
		Operations: runtime.lots.List(),
		Chambers:   runtime.chambers.States(),
		Wafers:     runtime.wafers.States(),
		Clean:      runtime.clean.States(),
		SavedAt:    runtime.clock.Now(),
	}
	done := make(chan error, 1)
	go func() { done <- runtime.snapshots.Save("runtime", snapshot) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}
