package leveldb_locks

import (
	"context"
	"fmt"

	leveldb_storage "github.com/storage-lock/go-leveldb-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
	"github.com/syndtr/goleveldb/leveldb"
)

// 本文件补齐 T4 审查发现的透传缺口：leveldb-locks 此前完全没有「底层 Storage
// 参数」入口，调用方无法指定 KeyPrefix。
//
// 关于时间源：LevelDBStorageOptions 没有 TimeProvider 字段，GetTime 固定为
// time.Now()，因此这里**有意不提供**时间源注入——单机嵌入式介质本就没有服务端时钟，
// 需要外部时间源时应直接使用 go-leveldb-storage 自行包装（见 REVIEW_FACTORY_AND_LOCKS.md）。
//
// 注意：工厂按 db 指针（或 path 字符串）单例缓存，第一次初始化后 storageOptions
// 不再生效。

// GetLevelDBLockFactoryByDBWithStorageOptions 与 GetLevelDBLockFactoryByDB 相同，
// 可额外指定底层 LevelDBStorageOptions。storageOptions 为 nil 时等价于旧入口。
//
// storageOptions 的 ConnectionManager 会被强制替换为「复用入参 db」的连接管理器；
// 其余字段（KeyPrefix）按调用方传入的值生效。
func GetLevelDBLockFactoryByDBWithStorageOptions(ctx context.Context, db *leveldb.DB, storageOptions *leveldb_storage.LevelDBStorageOptions) (*storage_lock_factory.StorageLockFactory[*leveldb.DB], error) {
	if storageOptions == nil {
		return GetLevelDBLockFactoryByDB(ctx, db)
	}
	if db == nil {
		return nil, fmt.Errorf("db can not nil")
	}
	return dbStorageLockFactoryBeanFactory.GetOrInit(ctx, db, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*leveldb.DB], error) {
		storageOptions.SetConnectionManager(leveldb_storage.NewLevelDBConnectionManagerFromDB(db))
		storage, err := newLevelDBStorage(ctx, storageOptions)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*leveldb.DB](storage, storageOptions.ConnectionManager), nil
	})
}

// NewLevelDBLockByDBWithStorageOptions 从已有 db + 底层 Storage 选项 + 锁选项创建锁。
func NewLevelDBLockByDBWithStorageOptions(ctx context.Context, db *leveldb.DB, lockId string, storageOptions *leveldb_storage.LevelDBStorageOptions, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := GetLevelDBLockFactoryByDBWithStorageOptions(ctx, db, storageOptions)
	if err != nil {
		return nil, err
	}
	if options == nil {
		return factory.CreateLock(lockId)
	}
	if options.LockId == "" {
		options.LockId = lockId
	}
	return factory.CreateLockWithOptions(options)
}

// GetLevelDBLockFactoryByPathWithStorageOptions 与 GetLevelDBLockFactoryByPath 相同，
// 可额外指定底层 LevelDBStorageOptions。storageOptions 为 nil 时等价于旧入口。
func GetLevelDBLockFactoryByPathWithStorageOptions(ctx context.Context, path string, storageOptions *leveldb_storage.LevelDBStorageOptions) (*storage_lock_factory.StorageLockFactory[*leveldb.DB], error) {
	if storageOptions == nil {
		return GetLevelDBLockFactoryByPath(ctx, path)
	}
	return pathStorageLockFactoryBeanFactory.GetOrInit(ctx, path, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*leveldb.DB], error) {
		storageOptions.SetConnectionManager(leveldb_storage.NewLevelDBConnectionManagerFromPath(path))
		storage, err := newLevelDBStorage(ctx, storageOptions)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*leveldb.DB](storage, storageOptions.ConnectionManager), nil
	})
}

// NewLevelDBLockByPathWithStorageOptions 从 path + 底层 Storage 选项 + 锁选项创建锁。
func NewLevelDBLockByPathWithStorageOptions(ctx context.Context, path string, lockId string, storageOptions *leveldb_storage.LevelDBStorageOptions, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := GetLevelDBLockFactoryByPathWithStorageOptions(ctx, path, storageOptions)
	if err != nil {
		return nil, err
	}
	if options == nil {
		return factory.CreateLock(lockId)
	}
	if options.LockId == "" {
		options.LockId = lockId
	}
	return factory.CreateLockWithOptions(options)
}
