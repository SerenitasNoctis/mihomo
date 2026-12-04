package mmdb

import (
	"sync"

	"github.com/metacubex/mihomo/common/atomic"
	mihomoOnce "github.com/metacubex/mihomo/common/once"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/log"

	"github.com/oschwald/maxminddb-golang"
)

type databaseType = uint8

const (
	typeMaxmind databaseType = iota
	typeSing
	typeMetaV0
)

var (
	ipReader  atomic.Pointer[IPReader]
	asnReader atomic.Pointer[ASNReader]
	ipOnce    sync.Once
	asnOnce   sync.Once
)

// newIPReader builds an IPReader and stamps its database type from the mmdb
// metadata, so every load site shares one classification.
func newIPReader(reader *maxminddb.Reader) IPReader {
	r := IPReader{Reader: reader}
	switch reader.Metadata.DatabaseType {
	case "sing-geoip":
		r.databaseType = typeSing
	case "Meta-geoip0":
		r.databaseType = typeMetaV0
	default:
		r.databaseType = typeMaxmind
	}
	return r
}

func LoadFromBytes(buffer []byte) {
	ipOnce.Do(func() {
		mmdb, err := maxminddb.FromBytes(buffer)
		if err != nil {
			log.Fatalln("Can't load mmdb: %s", err.Error())
		}
		reader := newIPReader(mmdb)
		ipReader.Store(&reader)
	})
}

func Verify(path string) bool {
	instance, err := maxminddb.Open(path)
	if err == nil {
		instance.Close()
	}
	return err == nil
}

func IPInstance() IPReader {
	ipOnce.Do(func() {
		mmdbPath := C.Path.MMDB()
		log.Infoln("Load MMDB file: %s", mmdbPath)
		mmdb, err := maxminddb.Open(mmdbPath)
		if err != nil {
			log.Fatalln("Can't load MMDB: %s", err.Error())
		}
		reader := newIPReader(mmdb)
		ipReader.Store(&reader)
	})

	if v := ipReader.Load(); v != nil {
		return *v
	}
	return IPReader{}
}

func ASNInstance() ASNReader {
	asnOnce.Do(func() {
		ASNPath := C.Path.ASN()
		log.Infoln("Load ASN file: %s", ASNPath)
		asn, err := maxminddb.Open(ASNPath)
		if err != nil {
			log.Fatalln("Can't load ASN: %s", err.Error())
		}
		reader := ASNReader{Reader: asn}
		asnReader.Store(&reader)
	})

	if v := asnReader.Load(); v != nil {
		return *v
	}
	return ASNReader{}
}

func ReloadIP() {
	mihomoOnce.Reset(&ipOnce)
	ipReader.Store(nil)
}

func ReloadASN() {
	mihomoOnce.Reset(&asnOnce)
	asnReader.Store(nil)
}
