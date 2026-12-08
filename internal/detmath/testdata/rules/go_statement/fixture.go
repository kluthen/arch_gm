package fixture

func tick(boxes []float64) {
	done := make(chan struct{})
	go func() { close(done) }()
	<-done
}
