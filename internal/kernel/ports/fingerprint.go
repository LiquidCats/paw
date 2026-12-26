package ports

type Fingerprinter interface {
	Compute(data []byte) string
}
