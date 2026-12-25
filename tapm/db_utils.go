// Author: Lutong.li
package tapm

import (
	"database/sql"
	"log"
)

type dButil struct{}

var DButil = &dButil{}

func (d *dButil) Query(rows *sql.Rows, err any) []map[string]interface{} {
	if err != nil {
		return nil
	}
	if rows == nil {
		return []map[string]interface{}{}
	}
	defer rows.Close()
	columns, err := rows.Columns()
	scanArgs := make([]interface{}, len(columns))
	values := make([]interface{}, len(columns))
	for j := range values {
		scanArgs[j] = &values[j]
	}
	res := make([]map[string]interface{}, 0, 5)
	for rows.Next() {
		record := make(map[string]interface{})
		rows.Scan(scanArgs...)
		for i, col := range values {
			if col != nil {
				switch col.(type) {
				case []byte:
					record[columns[i]] = string(values[i].([]byte))
				default:
					record[columns[i]] = col
				}
			}
		}
		res = append(res, record)
	}
	return res
}

func (d *dButil) QueryFirst(rows *sql.Rows, err any) map[string]interface{} {
	if err != nil {
		log.Printf("QueryFirst err: %v", err)
		return nil
	}
	res := d.Query(rows, err)
	if len(res) > 0 {
		return res[0]
	}
	return nil
}
