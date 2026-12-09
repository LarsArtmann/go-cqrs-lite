package eventcatalog

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
)

func TestToFlowSteps_ChannelStepRendersChannelPointer(t *testing.T) {
	t.Parallel()

	steps := toFlowSteps([]catalog.FlowStep{
		{
			ID:      "notify-channel",
			Title:   "Notify Channel",
			Summary: "Send via the order notification channel",
			Channel: &catalog.FlowStepRef{ID: "order-notifications", Version: "1.0.0"},
		},
		{
			ID:    "no-channel",
			Title: "No Channel",
		},
	})

	if len(steps) != 2 {
		t.Fatalf("steps = %d, want 2", len(steps))
	}
	if steps[0].Channel == nil {
		t.Fatalf("channel step must render a channel pointer")
	}
	if steps[0].Channel.ID != "order-notifications" || steps[0].Channel.Version != "1.0.0" {
		t.Fatalf(
			"channel pointer = {id: %s, version: %s}, want {id: order-notifications, version: 1.0.0}",
			steps[0].Channel.ID,
			steps[0].Channel.Version,
		)
	}
	if steps[1].Channel != nil {
		t.Fatalf("step without a channel must not render a channel pointer")
	}

	fm := flowFM{ID: "order-flow", Name: "Order Flow", Version: "1.0.0", Steps: steps}
	content, err := renderMDX(fm, string(fm.Name), "", false)
	if err != nil {
		t.Fatalf("render frontmatter: %v", err)
	}

	channelIdx := strings.Index(content, "channel:")
	if channelIdx < 0 {
		t.Fatalf("channel block not rendered in frontmatter:\n%s", content)
	}
	for _, want := range []string{"id: order-notifications", "version: 1.0.0"} {
		if !strings.Contains(content, want) {
			t.Errorf("frontmatter missing %q:\n%s", want, content)
		}
	}
	if noChannelIdx := strings.Index(content, "id: no-channel"); noChannelIdx >= 0 && noChannelIdx < channelIdx {
		t.Errorf("channel block must render before the channel-less step:\n%s", content)
	}
	if strings.Count(content, "channel:") != 1 {
		t.Errorf("expected exactly one channel: entry (steps without a channel must not render one):\n%s", content)
	}
}
