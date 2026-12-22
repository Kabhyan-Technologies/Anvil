package bus_test

import (
	"context"
	"testing"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driven/memory"
	"github.com/Kabhyan-Technologies/Anvil/core/bus"
	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
)

type panicCmd struct{}

func TestRecoveryMiddlewareCatchesPanic(t *testing.T) {
	log := memory.NewRecordingLogger()
	b := bus.New(bus.Recovery(log))

	bus.Register(b, func(_ context.Context, _ panicCmd) (string, error) {
		panic("boom")
	})

	_, err := bus.Dispatch[panicCmd, string](b, context.Background(), panicCmd{})
	if err == nil {
		t.Fatalf("expected recovered error, got nil")
	}
	if anvilerrors.KindOf(err) != anvilerrors.KindInternal {
		t.Fatalf("expected KindInternal, got %v", anvilerrors.KindOf(err))
	}
	if len(log.Entries()) != 1 || log.Entries()[0].Level != "error" {
		t.Fatalf("expected 1 error log entry, got %+v", log.Entries())
	}
}
