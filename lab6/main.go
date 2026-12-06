package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func calcFactorial(n int) {
	time.Sleep(300 * time.Millisecond)
	result := uint64(1)
	for i := 2; i <= n; i++ {
		result *= uint64(i)
	}
	fmt.Printf("[факториал] %d! = %d\n", n, result)
}

func genRandom(count int) {
	for i := 0; i < count; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("[случайные] %d\n", rand.Intn(100))
	}
}

func sumSeries(n int) {
	time.Sleep(200 * time.Millisecond)
	sum := 0.0
	for i := 1; i <= n; i++ {
		sum += 1.0 / float64(i)
	}
	fmt.Printf("[ряд] сумма 1..1/%d = %.4f\n", n, sum)
}

func task1() {
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); calcFactorial(10) }()
	go func() { defer wg.Done(); genRandom(5) }()
	go func() { defer wg.Done(); sumSeries(10) }()
	wg.Wait()
	fmt.Println()
}

func fibGenerator(n int, out chan<- int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		out <- a
		a, b = b, a+b
	}
	close(out)
}

func task2() {
	ch := make(chan int)
	go fibGenerator(10, ch)

	done := make(chan struct{})
	go func() {
		fmt.Print("Числа Фибоначчи: ")
		for v := range ch {
			fmt.Print(v, " ")
		}
		fmt.Println()
		close(done)
	}()
	<-done
	fmt.Println()
}

func task3() {
	numCh := make(chan int)
	parityCh := make(chan string)

	go func() {
		defer close(numCh)
		for i := 0; i < 6; i++ {
			numCh <- rand.Intn(100)
			time.Sleep(80 * time.Millisecond)
		}
	}()

	go func() {
		defer close(parityCh)
		for i := 0; i < 6; i++ {
			n := rand.Intn(100)
			word := "нечётное"
			if n%2 == 0 {
				word = "чётное"
			}
			parityCh <- fmt.Sprintf("%d — %s", n, word)
			time.Sleep(120 * time.Millisecond)
		}
	}()

	done := 0
	for done < 2 {
		select {
		case n, ok := <-numCh:
			if !ok {
				numCh = nil
				done++
				continue
			}
			fmt.Printf("число: %d\n", n)
		case p, ok := <-parityCh:
			if !ok {
				parityCh = nil
				done++
				continue
			}
			fmt.Println("чётность:", p)
		}
	}
	fmt.Println()
}

func task4() {
	const N = 1000

	var wg sync.WaitGroup
	counter := 0
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); counter++ }()
	}
	wg.Wait()
	fmt.Printf("Без мьютекса: counter = %d (ожидалось %d)\n", counter, N)

	var mu sync.Mutex
	counter = 0
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Printf("С мьютексом:  counter = %d (ожидалось %d)\n", counter, N)
	fmt.Println()
}

type Request struct {
	A, B float64
	Op   string
}

type Response struct {
	Req    Request
	Result float64
	Err    error
}

func calcWorker(reqs <-chan Request, resps chan<- Response) {
	for r := range reqs {
		var (
			val float64
			err error
		)
		switch r.Op {
		case "+":
			val = r.A + r.B
		case "-":
			val = r.A - r.B
		case "*":
			val = r.A * r.B
		case "/":
			if r.B == 0 {
				err = fmt.Errorf("деление на ноль")
			} else {
				val = r.A / r.B
			}
		default:
			err = fmt.Errorf("неизвестная операция %q", r.Op)
		}
		resps <- Response{Req: r, Result: val, Err: err}
	}
}

func task5() {
	reqs := make(chan Request)
	resps := make(chan Response)

	for i := 0; i < 3; i++ {
		go calcWorker(reqs, resps)
	}

	requests := []Request{
		{10, 5, "+"},
		{10, 5, "-"},
		{10, 5, "*"},
		{10, 5, "/"},
		{7, 0, "/"},
		{4, 2, "^"},
	}

	go func() {
		for _, r := range requests {
			reqs <- r
		}
		close(reqs)
	}()

	for i := 0; i < len(requests); i++ {
		resp := <-resps
		if resp.Err != nil {
			fmt.Printf("%.1f %s %.1f = ошибка: %v\n",
				resp.Req.A, resp.Req.Op, resp.Req.B, resp.Err)
		} else {
			fmt.Printf("%.1f %s %.1f = %.2f\n",
				resp.Req.A, resp.Req.Op, resp.Req.B, resp.Result)
		}
	}
	fmt.Println()
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func workerPool(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		results <- fmt.Sprintf("Воркер %d: %q -> %q", id, job, reverse(job))
	}
}

func task6() {
	workers := 0
	fmt.Print("Количество воркеров: ")
	fmt.Scan(&workers)
	if workers < 1 {
		workers = 1
	}

	lines := []string{
		"hello world",
		"программирование",
		"Go",
		"горутины и каналы",
		"worker pool",
		"mutex",
		"канал",
		"числа 12345",
	}

	jobs := make(chan string, len(lines))
	results := make(chan string, len(lines))

	var wg sync.WaitGroup
	for i := 1; i <= workers; i++ {
		wg.Add(1)
		go workerPool(i, jobs, results, &wg)
	}

	for _, line := range lines {
		jobs <- line
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		fmt.Println(r)
	}
	fmt.Println()
}

func main() {
	task1()
	task2()
	task3()
	task4()
	task5()
	task6()
}
