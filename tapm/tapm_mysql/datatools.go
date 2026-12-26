// Author: Lutong.li
package tapm_mysql

import (
	"database/sql/driver"
)

func ToInterfaceArray(args []driver.NamedValue) []any {
	list := make([]any, 0, len(args))
	for _, v := range args {
		list = append(list, v.Value)
	}
	return list
}
