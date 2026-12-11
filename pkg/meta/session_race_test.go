/*
 * JuiceFS, Copyright 2020 Juicedata, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package meta

import (
	"path"
	"testing"
	"time"
)

type slowNewSessionEngine struct {
	engine
	delay time.Duration
}

func (e slowNewSessionEngine) doNewSession(sinfo []byte, update bool) error {
	time.Sleep(e.delay)
	return e.engine.doNewSession(sinfo, update)
}

func TestNewSessionSlowerThanHeartbeat(t *testing.T) {
	conf := testConfig()
	conf.Heartbeat = 100 * time.Millisecond
	client, err := newSQLMeta("sqlite3", path.Join(t.TempDir(), "jfs-slow-session.db"), conf)
	if err != nil {
		t.Fatalf("create meta: %s", err)
	}
	m := client.(*dbMeta)
	t.Cleanup(func() { _ = m.Shutdown() })
	if err := m.Reset(); err != nil {
		t.Fatalf("reset meta: %s", err)
	}
	if err := m.Init(testFormat(), true); err != nil {
		t.Fatalf("init meta: %s", err)
	}
	if _, err := m.Load(true); err != nil {
		t.Fatalf("load meta: %s", err)
	}
	m.en = slowNewSessionEngine{engine: m, delay: 5 * conf.Heartbeat}

	if err := m.NewSession(true); err != nil {
		t.Fatalf("new session: %s", err)
	}
	t.Cleanup(func() { _ = m.CloseSession() })
	sessions, err := m.ListSessions()
	if err != nil {
		t.Fatalf("list sessions: %s", err)
	}
	if len(sessions) != 1 || sessions[0].Sid != m.sid {
		sids := make([]uint64, 0, len(sessions))
		for _, s := range sessions {
			sids = append(sids, s.Sid)
		}
		t.Fatalf("session start slower than the heartbeat left sessions %v, want only %d", sids, m.sid)
	}
}
