package server

import (
	"encoding/binary"

	"github.com/go-mysql-org/go-mysql/mysql"
)

func parseBinlogDump(data []byte) (mysql.Position, error) {
	if len(data) < 10 {
		return mysql.Position{}, mysql.ErrMalformPacket
	}
	var p mysql.Position
	p.Pos = binary.LittleEndian.Uint32(data[0:4])
	p.Name = string(data[10:])

	return p, nil
}

func parseBinlogDumpGTID(data []byte) (*mysql.MysqlGTIDSet, error) {
	// data = payload after COM_BINLOG_DUMP_GTID cmd-byte

	// flags(2) + server_id(4) + name_size(4) + pos(8) + data_size(4)
	if len(data) < 22 {
		return nil, mysql.ErrMalformPacket
	}

	pos := 0
	pos += 2 // flags
	pos += 4 // server_id

	// READ_INT(name_size, 4) в MySQL — это offset 6
	nameSize := int(binary.LittleEndian.Uint32(data[pos : pos+4]))
	pos += 4

	if len(data) < pos+nameSize+8+4 {
		return nil, mysql.ErrMalformPacket
	}

	// READ_STRING(name, name_size, ...)
	pos += nameSize

	// READ_INT(pos, 8)
	pos += 8

	// READ_INT(data_size, 4)
	dataSize := int(binary.LittleEndian.Uint32(data[pos : pos+4]))
	pos += 4

	if len(data) < pos+dataSize {
		return nil, mysql.ErrMalformPacket
	}

	// add_gtid_encoding(packet_position, data_size)
	return mysql.DecodeMysqlGTIDSet(data[pos : pos+dataSize])
}
