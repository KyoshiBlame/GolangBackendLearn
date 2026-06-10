package main

import "time"

type worker struct {
	clsCh      chan struct{}
	cllsDoneCh chan struct{}
}

// стандартный паттерн для того чтобы гарантированно нужно дождаться выполнения всех горутин
func doneWStruct() worker {
	worker := worker{
		clsCh:      make(chan struct{}),
		cllsDoneCh: make(chan struct{}),
	}

	go func() {
		ticker := time.NewTicker(time.Second)
		defer func() {
			ticker.Stop()
			close(worker.cllsDoneCh)
		}()

		for {
			select {
			case <-worker.clsCh:
				return
			default:
			}
			select {
			case <-worker.clsCh:
				return
			case <-ticker.C:

			}
		}
	}()
	return worker
}

func (w *worker) shotdown() {
	close(w.clsCh)
	<-w.cllsDoneCh
}

func main() {
	worker := doneWStruct()
	time.Sleep(5 * time.Second)
	worker.shotdown()
}
