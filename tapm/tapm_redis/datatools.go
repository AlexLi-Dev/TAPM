// Author: Lutong.li
package tapm_redis

func truncate(query string) string {
	if len(query) > 1024 {
		return query[:1024]
	}
	return query
}
