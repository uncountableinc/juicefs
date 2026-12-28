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
	"os"
	"path"
	"testing"
	"time"
)

const syncDirStatDeadline = 5 * time.Second

func testSyncDirStatOverStoredStat(t *testing.T, client Meta) {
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
	if _, err := m.db.Insert(&dirStats{Inode: RootInode, UsedInodes: 7}); err != nil {
		t.Fatalf("store root dir stat: %s", err)
	}

	start := time.Now()
	stat, st := m.doSyncDirStat(Background(), RootInode)
	elapsed := time.Since(start)
	if st != 0 {
		t.Fatalf("sync root dir stat over a stored stat after %s: %s", elapsed, st)
	}
	if elapsed > syncDirStatDeadline {
		t.Fatalf("sync root dir stat over a stored stat took %s", elapsed)
	}
	stored := dirStats{Inode: RootInode}
	if ok, err := m.db.Get(&stored); err != nil || !ok {
		t.Fatalf("read root dir stat: found %t, %v", ok, err)
	}
	if stored.UsedInodes != stat.inodes || stored.UsedSpace != stat.space || stored.DataLength != stat.length {
		t.Fatalf("stored root dir stat %+v, want %+v", stored, *stat)
	}
}

func TestSyncDirStatOverStoredStatSQLite(t *testing.T) {
	client, err := newSQLMeta("sqlite3", path.Join(t.TempDir(), "jfs-sync-dir-stat.db"), testConfig())
	if err != nil {
		t.Fatalf("create meta: %s", err)
	}
	testSyncDirStatOverStoredStat(t, client)
}

func TestSyncDirStatOverStoredStatPostgreSQL(t *testing.T) { //skip mutate
	if os.Getenv("SKIP_NON_CORE") == "true" {
		t.Skipf("skip non-core test")
	}
	client, err := newSQLMeta("postgres", "localhost:5432/test?sslmode=disable", testConfig())
	if err != nil || client.Name() != "postgres" {
		t.Fatalf("create meta: %s", err)
	}
	testSyncDirStatOverStoredStat(t, client)
}
