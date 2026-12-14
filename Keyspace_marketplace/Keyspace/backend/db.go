package main

/*
#cgo LDFLAGS: -lsqlite3
#include <sqlite3.h>
#include <stdlib.h>
static int bind_text_copy(sqlite3_stmt *s,int i,const char *v,int n){return sqlite3_bind_text(s,i,v,n,SQLITE_TRANSIENT);}
*/
import "C"
import (
	"fmt"
	"sync"
	"unsafe"
)

type Row map[string]any

// DB owns one SQLite connection. Callers hold mu for complete request transactions.
type DB struct {
	conn *C.sqlite3
	mu   sync.Mutex
}

func openDB(path string) (*DB, error) {
	p := C.CString(path)
	defer C.free(unsafe.Pointer(p))
	d := &DB{}
	if C.sqlite3_open(p, &d.conn) != C.SQLITE_OK {
		e := d.err()
		C.sqlite3_close(d.conn)
		return nil, e
	}
	C.sqlite3_busy_timeout(d.conn, 5000)
	if e := d.script("PRAGMA foreign_keys=ON; PRAGMA journal_mode=WAL;"); e != nil {
		d.close()
		return nil, e
	}
	return d, nil
}
func (d *DB) err() error { return fmt.Errorf("sqlite: %s", C.GoString(C.sqlite3_errmsg(d.conn))) }
func (d *DB) script(q string) error {
	s := C.CString(q)
	defer C.free(unsafe.Pointer(s))
	if C.sqlite3_exec(d.conn, s, nil, nil, nil) != C.SQLITE_OK {
		return d.err()
	}
	return nil
}
func (d *DB) query(q string, args ...any) ([]Row, error) {
	s := C.CString(q)
	defer C.free(unsafe.Pointer(s))
	var st *C.sqlite3_stmt
	if C.sqlite3_prepare_v2(d.conn, s, -1, &st, nil) != C.SQLITE_OK {
		return nil, d.err()
	}
	defer C.sqlite3_finalize(st)
	if int(C.sqlite3_bind_parameter_count(st)) != len(args) {
		return nil, fmt.Errorf("parameter count mismatch")
	}
	for i, v := range args {
		var rc C.int
		j := C.int(i + 1)
		switch x := v.(type) {
		case string:
			p := C.CString(x)
			rc = C.bind_text_copy(st, j, p, C.int(len(x)))
			C.free(unsafe.Pointer(p))
		case int:
			rc = C.sqlite3_bind_int64(st, j, C.sqlite3_int64(x))
		case int64:
			rc = C.sqlite3_bind_int64(st, j, C.sqlite3_int64(x))
		case nil:
			rc = C.sqlite3_bind_null(st, j)
		default:
			return nil, fmt.Errorf("unsupported SQL argument %T", v)
		}
		if rc != C.SQLITE_OK {
			return nil, d.err()
		}
	}
	out := []Row{}
	for {
		switch C.sqlite3_step(st) {
		case C.SQLITE_DONE:
			return out, nil
		case C.SQLITE_ROW:
			r := Row{}
			for i := C.int(0); i < C.sqlite3_column_count(st); i++ {
				k := C.GoString(C.sqlite3_column_name(st, i))
				switch C.sqlite3_column_type(st, i) {
				case C.SQLITE_INTEGER:
					r[k] = int64(C.sqlite3_column_int64(st, i))
				case C.SQLITE_FLOAT:
					r[k] = float64(C.sqlite3_column_double(st, i))
				case C.SQLITE_NULL:
					r[k] = nil
				default:
					r[k] = C.GoStringN((*C.char)(unsafe.Pointer(C.sqlite3_column_text(st, i))), C.sqlite3_column_bytes(st, i))
				}
			}
			out = append(out, r)
		default:
			return nil, d.err()
		}
	}
}
func (d *DB) lastID() int64 { return int64(C.sqlite3_last_insert_rowid(d.conn)) }
func (d *DB) changes() int  { return int(C.sqlite3_changes(d.conn)) }

func (d *DB) close() { C.sqlite3_close(d.conn) }
