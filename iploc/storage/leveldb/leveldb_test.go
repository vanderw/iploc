package storage

import (
	"os"
	"testing"

	"github.com/syndtr/goleveldb/leveldb"
)

func TestWorkingDir(t *testing.T) {
	d, _ := os.Getwd()
	t.Log("CurrentDir:", d)
}

func TestLevelDB(t *testing.T) {
	l, err := leveldb.OpenFile("../../../ipgeo", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	val, err := l.Get([]byte("ip|98.142.141.184"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(val))
}
