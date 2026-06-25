package main

func BasicJoin(elems []string) string {
	var buf []byte

	for _, s := range elems {
		buf = append(buf, s...)
	}
	return string(buf)
}
