package exercises

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"time"
)

// StateFile 是默认的进度文件名（与 info.toml 放在一起）。
const StateFile = ".golings-state.json"

const dayLayout = "2006-01-02"

// Tracker 是持久化的进度元数据。文件标记（"I AM NOT
// DONE"）仍然是是否完成的唯一事实来源；这里只记录每个练习
// 首次完成的时间以及最后的位置。连续天数由完成时间戳推导，
// 从不存储，因此不会漂移。
type Tracker struct {
	// Completed 将练习名映射到首次完成的 RFC3339 时间戳。
	Completed map[string]string `json:"completed"`
	Current   string            `json:"current"`

	path string
}

// LoadState 读取状态文件。文件缺失时返回一个空且可用的 State。
func LoadState(path string) (*Tracker, error) {
	s := &Tracker{Completed: map[string]string{}, path: path}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return s, err
	}
	if s.Completed == nil {
		s.Completed = map[string]string{}
	}
	s.path = path
	return s, nil
}

// Save 写入状态文件（美化缩进）。
func (s *Tracker) Save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o600)
}

// IsDone 报告该练习是否有已记录的完成状态。
func (s *Tracker) IsDone(name string) bool {
	_, ok := s.Completed[name]
	return ok
}

// DoneCount 返回已完成的练习数量。
func (s *Tracker) DoneCount() int { return len(s.Completed) }

// Unmark 清除某个练习的完成记录（由 reset 使用）。连续天数作为
// 活跃日期的历史记录，故意保持不变。
func (s *Tracker) Unmark(name string) { delete(s.Completed, name) }

// MarkDone 记录在 now 时刻的首次完成。
// 重复标记已完成的练习是空操作。
func (s *Tracker) MarkDone(name string, now time.Time) {
	if _, ok := s.Completed[name]; ok {
		return
	}
	s.Completed[name] = now.Format(time.RFC3339)
}

// Streak 是以最近一次完成为终点、至少完成一个练习的连续天数。
// 由完成时间戳推导，因此重置练习会自动降低它。
func (s *Tracker) Streak() int {
	days := map[string]bool{}
	latest := ""
	for _, ts := range s.Completed {
		tm, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			continue
		}
		d := tm.Format(dayLayout)
		days[d] = true
		if d > latest { // YYYY-MM-DD 按时间顺序排序
			latest = d
		}
	}
	if latest == "" {
		return 0
	}
	cur, _ := time.Parse(dayLayout, latest)
	count := 0
	for days[cur.Format(dayLayout)] {
		count++
		cur = cur.AddDate(0, 0, -1)
	}
	return count
}

// Reconcile 为磁盘上已经 Done 但没有记录时间戳的练习
// 回填完成记录（例如在状态文件出现之前就已完成）。
func (s *Tracker) Reconcile(doneNames []string, now time.Time) {
	for _, name := range doneNames {
		s.MarkDone(name, now)
	}
}
