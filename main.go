package main

import (
	"fmt"
	"time"
	"math/rand"
	"sync"
)

// 1. Параллельные задачи (WaitGroup)
func task1() {
	fmt.Println("1 задание: Параллельные задачи")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) 
		go func(id int) {
			defer wg.Done() 
			fmt.Printf("Task %d started\n", id)
			fmt.Printf("Task %d finished\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("All tasks finished")
}


// 2. Параллельная сумма (Каналы / Мутекс)

func task2() {
	fmt.Println("2 задание: Параллельная сумма")
	numbers := []int{4, 8, 15, 16, 23}
	fmt.Println("Массив чисел:", numbers)

	var wg sync.WaitGroup
	var mu sync.Mutex
	totalSum := 0

	for _, num := range numbers {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			
			mu.Lock()         
			totalSum += n    
			mu.Unlock()     
		}(num)
	}

	wg.Wait()
	fmt.Println("Общая сумма:", totalSum)
}


// 3. Параллельная обработка строк

func task3() {
	fmt.Println("3 задание: Длина строк")
	words := []string{"go", "is", "awesome", "for", "concurrency"}
	var wg sync.WaitGroup

	for _, word := range words {
		wg.Add(1)
		go func(w string) {
			defer wg.Done()
			fmt.Printf("Слово: %q -> длина: %d\n", w, len(w))
		}(word)
	}

	wg.Wait()
}


// 4. 10 параллельных задач (Таймаут 100мс)

func task4() {
	fmt.Println("4 задание: 10 задач со сном")
	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(100 * time.Millisecond) // Спим 100мс
			fmt.Printf("Задача №%d выполнена\n", id)
		}(i)
	}

	wg.Wait()
}


// 5. Проверка чисел (Четное/Нечетное)

func task5() {
	fmt.Println("5 задание: Четность/Нечетность")
	
	numbers := make([]int, 10)
	for i := range numbers {
		numbers[i] = rand.Intn(100)
	}

	var wg sync.WaitGroup

	for _, num := range numbers {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if n%2 == 0 {
				fmt.Printf("Число %d — ЧЁТНОЕ\n", n)
			} else {
				fmt.Printf("Число %d — НЕЧЁТНОЕ\n", n)
			}
		}(num)
	}

	wg.Wait()
}


// 6. Безопасный счётчик (sync.Mutex)

func task6() {
	fmt.Println("6 задание: Безопасный счетчик")
	var wg sync.WaitGroup
	var mu sync.Mutex
	counter := 0

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()   
			counter++  
			mu.Unlock()
		}()
	}

	wg.Wait()
	fmt.Println("Итоговый счетчик (ожидается 100):", counter)
}


// 7. Безопасный банк

func task7() {
	fmt.Println("7 задание: Безопасный банк")
	var wg sync.WaitGroup
	var mu sync.Mutex
	balance := 1000

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			balance -= 100
			mu.Unlock()
		}()
	}

	wg.Wait()
	fmt.Println("Итоговый баланс (ожидается 0):", balance)
}


// 8. Безопасный map (sync.Map или Mutex)

func task8() {
	fmt.Println("8 задание: Безопасный Map")
	var wg sync.WaitGroup
	
	var safeMap sync.Map 

	for i := 1; i <= 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			safeMap.Store(id, id*id) 
		}(i)
	}

	wg.Wait()
	
	
	val, _ := safeMap.Load(5)
	fmt.Println("Квадрат числа 5 равен:", val)
	val2, _ := safeMap.Load(50)
	fmt.Println("Квадрат числа 50 равен:", val2)
}


// 9. Параллельная обработка данных (Квадраты в Slice)

func task9() {
	fmt.Println("9 задание: Квадраты чисел в общий Slice")
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8}
	
	var wg sync.WaitGroup
	var mu sync.Mutex
	var resultSlice []int

	for _, num := range numbers {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			square := n * n
			
			mu.Lock()
			resultSlice = append(resultSlice, square) // Добавление в слайс должно быть защищено мьютексом
			mu.Unlock()
		}(num)
	}

	wg.Wait()
	fmt.Println("Итоговый слайс квадратов:", resultSlice)
}


// 10. Подсчет статистики

func task10() {
	fmt.Println("10 задание: Подсчет статистики")
	var wg sync.WaitGroup
	var mu sync.Mutex
	
	success := 0
	fail := 0

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			isSuccess := rand.Intn(2) == 0 
			
			mu.Lock()
			if isSuccess {
				success++
			} else {
				fail++
			}
			mu.Unlock()
		}()
	}

	wg.Wait()
	fmt.Printf("Статистика: Успешно (Success): %d | Ошибок (Fail): %d | Всего: %d\n", success, fail, success+fail)
}


func main() {
	
	rand.Seed(time.Now().UnixNano())

	task1()
	task2()
	task3()
	task4()
	task5()
	task6()
	task7()
	task8()
	task9()
	task10()
}