package report

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sarchlab/zeonica/core"
)

type progressEvent struct {
	opCode string
	pred   bool
	cycle  float64
}

func TestReportReturnAndLastStoreCycle(t *testing.T) {
	const note = "note: stores ran after the return"
	tests := []struct {
		name       string
		events     []progressEvent
		wantReturn *int64
		wantStore  *int64
		wantNote   bool
	}{
		{name: "neither", events: []progressEvent{{"ADD", true, 3}}},
		{
			name: "stores before the return",
			events: []progressEvent{
				{"STORE", true, 4},
				{"RETURN_VALUE", false, 5},
				{"RETURN_VALUE", true, 9},
				{"STORE", false, 12},
			},
			wantReturn: cyclePtr(9),
			wantStore:  cyclePtr(4),
		},
		{
			name: "stores after the return",
			events: []progressEvent{
				{"RETURN_VOID", true, 9},
				{"RETURN_VOID", true, 15},
				{"STORE", true, 20},
				{"STORE", true, 30},
			},
			wantReturn: cyclePtr(9),
			wantStore:  cyclePtr(30),
			wantNote:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for source, got := range reportsFor(t, tt.events) {
				if !reflect.DeepEqual(got.ReturnCycle, tt.wantReturn) {
					t.Errorf("%s: returnCycle = %v, want %v", source, show(got.ReturnCycle), show(tt.wantReturn))
				}
				if !reflect.DeepEqual(got.LastStoreCycle, tt.wantStore) {
					t.Errorf("%s: lastStoreCycle = %v, want %v", source, show(got.LastStoreCycle), show(tt.wantStore))
				}
				var summary bytes.Buffer
				PrintSummaryToWriter(got, &summary)
				if hasNote := strings.Contains(summary.String(), note); hasNote != tt.wantNote {
					t.Errorf("%s: summary has the late-store note = %t, want %t", source, hasNote, tt.wantNote)
				}
			}
		})
	}
}

// reportsFor builds the report both from runtime observations and from a log.
func reportsFor(t *testing.T, events []progressEvent) map[string]Report {
	t.Helper()

	observer := NewObserver()
	var log bytes.Buffer
	for _, event := range events {
		observer.Observe(core.TraceObservation{
			Msg: "Inst", OpCode: event.opCode, Pred: &event.pred, Time: &event.cycle,
			X: testIntPtr(0), Y: testIntPtr(0),
		})
		line, err := json.Marshal(map[string]any{
			"msg": "Inst", "OpCode": event.opCode, "Pred": event.pred, "Time": event.cycle, "X": 0, "Y": 0,
		})
		if err != nil {
			t.Fatalf("marshal event: %v", err)
		}
		log.Write(append(line, '\n'))
	}

	logPath := filepath.Join(t.TempDir(), "trace.json.log")
	if err := os.WriteFile(logPath, log.Bytes(), 0o600); err != nil {
		t.Fatalf("write log: %v", err)
	}
	fromLog, err := GenerateFromLog(GenerateOptions{LogPath: logPath})
	if err != nil {
		t.Fatalf("GenerateFromLog: %v", err)
	}
	return map[string]Report{"observer": observer.Build(GenerateOptions{}), "log": fromLog}
}

func cyclePtr(cycle int64) *int64 {
	return &cycle
}

func show(cycle *int64) any {
	if cycle == nil {
		return "none"
	}
	return *cycle
}
