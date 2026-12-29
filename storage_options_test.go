package leveldb_locks

// T4 回归测试：新增的 *WithStorageOptions 入口必须真正把 KeyPrefix 透传到底层
// LevelDBStorageOptions，且 nil 句柄返回错误而不是 panic。
//
// LevelDB 无 TimeProvider 字段（GetTime 固定 time.Now()），本包有意不提供时间源注入。

import (
	"context"
	"os"
	"testing"

	leveldb_storage "github.com/storage-lock/go-leveldb-storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/syndtr/goleveldb/leveldb"
)

func TestT4_StorageOptions_KeyPrefixPassthrough(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "storage-lock-t4-leveldb-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	db, err := leveldb.OpenFile(tmpDir, nil)
	require.NoError(t, err)
	defer db.Close()

	ctx := context.Background()
	prefix := "t4-prefix"
	factory, err := GetLevelDBLockFactoryByDBWithStorageOptions(ctx, db,
		leveldb_storage.NewLevelDBStorageOptions().SetKeyPrefix(prefix))
	require.NoError(t, err)
	require.NotNil(t, factory)

	lock, err := factory.CreateLock("t4-prefix-lock")
	require.NoError(t, err)
	require.NoError(t, lock.Lock(ctx, "t4-owner"))
	defer func() { assert.NoError(t, lock.UnLock(ctx, "t4-owner")) }()

	// 直接用同前缀读回原始 key：<prefix>:lock:<id>:json 真的生效，证明 KeyPrefix 已透传
	value, err := db.Get([]byte(prefix+":lock:t4-prefix-lock:json"), nil)
	require.NoError(t, err, "KeyPrefix 必须透传到 key 形状")
	assert.Contains(t, string(value), "t4-owner")
}

func TestT4_StorageOptions_NilOptionsFallsBack(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "storage-lock-t4-leveldb-nil-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	db, err := leveldb.OpenFile(tmpDir, nil)
	require.NoError(t, err)
	defer db.Close()

	ctx := context.Background()
	_, err = GetLevelDBLockFactoryByDBWithStorageOptions(ctx, db, nil)
	assert.NoError(t, err)
}

func TestT4_StorageOptions_NilInputsRejected(t *testing.T) {
	ctx := context.Background()
	_, err := GetLevelDBLockFactoryByDBWithStorageOptions(ctx, nil, leveldb_storage.NewLevelDBStorageOptions())
	assert.Error(t, err)
	_, err = NewLevelDBLockByDBWithStorageOptions(ctx, nil, "lock", leveldb_storage.NewLevelDBStorageOptions(), nil)
	assert.Error(t, err)

	// 旧入口同样必须拒绝 nil（此前直接进 BeanFactory 并在初始化时 panic）
	_, err = GetLevelDBLockFactoryByDB(ctx, nil)
	assert.Error(t, err)
	_, err = NewLevelDBLockByDB(ctx, nil, "lock")
	assert.Error(t, err)
}
