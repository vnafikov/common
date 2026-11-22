package storage

import "strconv"

func BucketByTenThousands(id int64) string {
	bucket := id / 10_000
	if bucket >= 100_000 {
		return strconv.FormatInt(bucket, 10)
	}

	b := []byte{'0', '0', '0', '0', '0'}
	for i := 4; bucket > 0 && i >= 0; i-- {
		b[i] = byte('0' + bucket%10)
		bucket /= 10
	}
	return string(b)
}
