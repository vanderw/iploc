package storage

import (
	"fmt"
	"iploc/iploc/provider"
	"iploc/iploc/provider/ipinfo"
	"strings"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/util"
	"github.com/vanderw/goskel/log"
	"github.com/vanderw/goskel/utils"
	"go.uber.org/zap"
)

const (
	PREFIX_IP = "ip|"
)

var (
	DefIpStore *IpStore
)

type IpStore struct {
	m  *utils.SyncMap[string, string] // ip => country_code
	db *leveldb.DB
}

func NewIpStore(dbFile string) *IpStore {
	s := &IpStore{
		m: utils.NewSyncMap[string, string](),
	}
	var err error
	s.db, err = leveldb.OpenFile(dbFile, nil)
	if err != nil {
		panic(err)
	}

	DefIpStore = s

	return s
}

func (s *IpStore) Load() error {
	iter := s.db.NewIterator(util.BytesPrefix([]byte(PREFIX_IP)), nil)
	for iter.Next() {
		key := string(iter.Key())
		if strings.HasPrefix(key, PREFIX_IP) {
			s.m.Store(strings.TrimPrefix(key, PREFIX_IP), string(iter.Value()))
			log.Debug("ip loaded", zap.String("key", key), zap.ByteString("value", iter.Value()))
		}
	}
	iter.Release()
	log.Info("ipgeo loaded")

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
	log.Debug("", zap.String("head3", head3))

	if v, ok := s.m.Load(head3); ok {
		log.Debug("cache hit", zap.String("ip", ip), zap.String("country_code", v))
		return v, nil
	}

	log.Debug("cache missed", zap.String("ip", ip))
	// not found, request ip geo API to get it and then save it to leveldb
	pvd := provider.Get(ipinfo.NAME)
	if pvd == nil {
		return "", fmt.Errorf("invalid provider:%s", ipinfo.NAME)
	}
	geo, err := pvd.Get(ip)
	if err != nil {
		return "", err
	}

	log.Debug("api get ip geo succeed", zap.String("ip", ip), zap.String("country_code", geo))

	go func() {
		s.m.Store(head3, geo)

		err = s.db.Put([]byte(fmt.Sprintf("%s%s", PREFIX_IP, head3)), []byte(geo), nil)
		if err != nil {
			log.Error("write to leveldb error", zap.Error(err))
		}
	}()

	return geo, nil
}
