// synctest1
// testing/synctest（Go 1.25）在“气泡”中运行测试代码。synctest.Wait()
// 阻塞直到气泡里的每个 goroutine 都空闲——这是“time.Sleep 然后祈祷”的确定性
// 替代。但 Wait 只在气泡内部有效；在气泡外调用它会 panic。主体必须包在
// synctest.Test 里。

// I AM NOT DONE
package main_test

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
)

func TestBubbleWait(t *testing.T) {
	// FIXME：这个测试主体调用了 synctest.Wait()，它只在气泡内部有效，
	// 所以按现状会 panic。把下面的一切包进：
	//   synctest.Test(t, func(t *testing.T) { ... })
	var count atomic.Int64
	for range 3 {
		go func() { count.Add(1) }()
	}
	synctest.Wait()
	if count.Load() != 3 {
		t.Errorf("want 3, got %d", count.Load())
	}
}
