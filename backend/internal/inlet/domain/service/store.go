package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	pb "github.com/fino-apps/inlet/go/inlet/v1"
	bolt "go.etcd.io/bbolt"
	"google.golang.org/protobuf/proto"
)

var (
	missing = errors.New("记录不存在，请刷新后重试")
	invalid = errors.New("请检查名称、目录和传输方向")
	busy    = errors.New("仍有任务使用此数据源，或传输正在进行")
	denied  = errors.New("请在 DSM 共享文件夹权限中为「系统内部用户」inlet 授予读写权限")
)

type Workspace struct {
	db        *bolt.DB
	vault     cipher.AEAD
	localRoot string
	wake      chan struct{}
	stop      context.CancelFunc
	done      chan struct{}
	failure   chan error
	mu        sync.Mutex
	current   *pb.TransferView
	bytes     *atomic.Int64
	cancel    context.CancelFunc
}

func Open(ctx context.Context, file, encoded, localRoot string) (*Workspace, error) {
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != 32 {
		return nil, errors.New("INLET_WEBDAV_CREDENTIAL_KEY must encode 32 bytes")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	vault, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}

	db, err := bolt.Open(file, 0600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		return nil, err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		if err := initHistory(tx); err != nil {
			return err
		}
		jobs, err := records[pb.TransferView](tx, "active")
		if err != nil {
			return err
		}
		for _, job := range jobs {
			if job.Status == "running" {
				job.Status = "interrupted"
				job.Details = append(job.Details, "服务中断，请核对目标后重试")
				if err := saveJob(tx, job); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, err
	}

	ctx, stop := context.WithCancel(ctx)
	w := &Workspace{
		db:        db,
		vault:     vault,
		localRoot: localRoot,
		wake:      make(chan struct{}, 1),
		stop:      stop,
		done:      make(chan struct{}),
		failure:   make(chan error, 1),
	}
	go w.worker(ctx)
	return w, nil
}

func (w *Workspace) Close() error {
	w.stop()
	<-w.done
	return w.db.Close()
}

func put(tx *bolt.Tx, bucket, id string, m proto.Message) error {
	data, err := proto.Marshal(m)
	if err != nil {
		return err
	}
	return tx.Bucket([]byte(bucket)).Put([]byte(id), data)
}

func read(tx *bolt.Tx, bucket, id string, m proto.Message) error {
	data := tx.Bucket([]byte(bucket)).Get([]byte(id))
	if data == nil {
		return missing
	}
	return proto.Unmarshal(data, m)
}

func records[T any, P interface {
	*T
	proto.Message
}](tx *bolt.Tx, bucket string) ([]*T, error) {
	var result []*T
	err := tx.Bucket([]byte(bucket)).ForEach(func(_, data []byte) error {
		item := new(T)
		if err := proto.Unmarshal(data, P(item)); err != nil {
			return err
		}
		result = append(result, item)
		return nil
	})
	return result, err
}
