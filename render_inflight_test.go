package renderer

import (
	"errors"
	"testing"
)

// Callers waiting on a render that panicked used to get a nil item with no error.
func TestWaitersOfAPanickedRenderGetAnError(t *testing.T) {
	r := &Renderer{}
	owned, owner := r.beginRender("key")
	waiting, second := r.beginRender("key")
	if !owner || second {
		t.Fatalf("owner = %v, second = %v; want one owner", owner, second)
	}

	func() {
		defer func() { _ = recover() }()
		defer r.finishRender("key", owned)
		panic("bad model")
	}()

	waiting.wg.Wait()
	if !errors.Is(waiting.err, errRenderPanicked) {
		t.Fatalf("err = %v, want errRenderPanicked", waiting.err)
	}
}
