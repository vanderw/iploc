package storage

import (
	"fmt"
	"iploc/iploc/provider"
	"strings"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/util"
	"github.com/vanderw/goskel/log"
	"github.com/vanderw/goskel/types/proto"
	"github.com/vanderw/goskel/utils"
	"go.uber.org/zap"
)

const (
	PREFIX_IP = "ip|"
)

type IpStore struct {
	m    *utils.SyncMap[string, string] // ip => country_code
	db   *leveldb.DB
	conf *proto.Api
}

func NewIpStore(dbFile string, conf *proto.Api) *IpStore {
	s := &IpStore{
		m:    utils.NewSyncMap[string, string](),
		conf: conf,
	}
	var err error
	s.db, err = leveldb.OpenFile(dbFile, nil)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *IpStore) Load() error {
	iter := s.db.NewIterator(util.BytesPrefix([]byte(PREFIX_IP)), nil)
	for iter.Next() {
		key := string(iter.Key())
		if strings.HasPrefix(key, PREFIX_IP) {
			s.m.Store(strings.TrimPrefix(key, PREFIX_IP), string(iter.Value()))
		}
	}
	iter.Release()
	return iter.Error()
}

func (s *IpStore) Close() {
	s.db.Close()
}

func (s *IpStore) Get(ip string) (string, error) {
	head3 := ""
	if utils.ValidIpv4(ip) {
		head3 = strings.Join(strings.Split(ip, ".")[:3], ".")
	} else if utils.ValidIpv6(ip) {
		fullv6 := utils.NomalizeIpv6(ip)
		head3 = strings.Join(strings.Split(fullv6, ":")[:3], ":")
	} else {
		return "", fmt.Errorf("invalid ip:%s", ip)
	}
	if v, ok := s.m.Load(head3); ok {
		return v, nil
	}
	// not found, request ip geo API to get it and then save it to leveldb
	pvd := provider.Get(s.conf.Name)
	if pvd == nil {
		return "", fmt.Errorf("invalid provider:%s", s.conf.Name)
	}
	geo, err := pvd.Get(ip)
	if err != nil {
		return "", err
	}

	go func() {
		err = s.db.Put([]byte(fmt.Sprintf("%s%s", PREFIX_IP, head3)), []byte(geo), nil)
		if err != nil {
			log.Error("write to leveldb error", zap.Error(err))
		}
	}()

	return geo, nil
}
