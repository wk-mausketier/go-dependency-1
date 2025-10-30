package depone

func Name() string {
	return "io.github.sbenchmark:go-dependency-one"
}

func VersionNumber() string {
	return "1.0.1"
}

func Version() string {
	return Name() + "," + VersionNumber()
}

