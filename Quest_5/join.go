package main

func Join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}

	var buf []byte

	for i, s := range strs {
		buf = append(buf, s...)

		if i < len(strs)-1 {
			buf = append(buf, sep...)
		}
	}
	return string(buf)
}
