package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"testing"
)

// 00118 内置水域标记种子（18 张水域 / 203,562 格）的全量摘要。
const builtinWaterMaskDigest = "cc503cff28e0cfd9cdfb5e2671812fd48668071fa48c2c99b47f81910ae1888e"

func waterMaskDigest(t *testing.T, db *DB) (int, string) {
	t.Helper()
	rows, err := db.SQL.Query(
		`SELECT loc,gx,gz,kind,depth,updated_ts FROM fish_water_mask ORDER BY loc,gz,gx`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	h := sha256.New()
	n := 0
	for rows.Next() {
		var loc, kind string
		var gx, gz int
		var depth float64
		var ts int64
		if err := rows.Scan(&loc, &gx, &gz, &kind, &depth, &ts); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(h, "%s|%d|%d|%s|%s|%d\n", loc, gx, gz, kind,
			strconv.FormatFloat(depth, 'f', -1, 64), ts)
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return n, hex.EncodeToString(h.Sum(nil))
}

// TestBuiltInWaterMaskSeed 锁定 00118 内置水域标记的规模、分类、深度范围与逐行摘要。
func TestBuiltInWaterMaskSeed(t *testing.T) {
	db := openIntegrityTestDB(t)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask`, 203562)
	assertCount(t, db, `SELECT COUNT(DISTINCT loc) FROM fish_water_mask`, 18)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask WHERE kind='sea'`, 94830)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask WHERE kind='pond'`, 71874)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask WHERE kind='river'`, 36792)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask WHERE kind='dead'`, 66)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask WHERE depth < 1 OR depth > 255`, 0)
	n, digest := waterMaskDigest(t, db)
	if n != 203562 || digest != builtinWaterMaskDigest {
		t.Fatalf("内置水域标记摘要 = %d/%s，期望 203562/%s", n, digest, builtinWaterMaskDigest)
	}
}

// TestBuiltInWaterMaskSeedSkipsExistingMap 已有水域标记的水域保持原样，空水域才补内置整图。
func TestBuiltInWaterMaskSeedSkipsExistingMap(t *testing.T) {
	db := openCatchHistoryDBAtVersion(t, 117)
	if _, err := db.SQL.Exec(`INSERT INTO fish_water_mask(loc,gx,gz,kind,depth,updated_ts)
		VALUES('亚马河',7,7,'pond',3.5,999)`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask WHERE loc='亚马河'`, 1)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask
		WHERE loc='亚马河' AND gx=7 AND gz=7 AND depth=3.5`, 1)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask WHERE loc='挪威海'`, 94830)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask WHERE loc='下通古斯卡河'`, 6595)
	assertCount(t, db, `SELECT COUNT(*) FROM fish_water_mask`, 203562-6671+1)
}
