package system_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

func TestDbg(t *testing.T) {
	d := causalGateDomain([]event.Type{"task.created"}, false, system.Emits("task.created", "task.craeted"))
	sys, err := causalGateSystem(t, d)
	t.Logf("err=%v sys=%v", err, sys != nil)
}
