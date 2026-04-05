package scanner

import (
	// "context" // context используется для управления отменой поиска
	"os"
	"path/filepath"
	"runtime" //для  NumCPU()
	"sort"
	"sync" // синхронизация горутин
)

type FileInfo struct {
	Path string
	Size int64
}

func FindFiles(
	// ctx context.Context, //для отмен
	root string, //C:/Users/alpha
	minSize, maxSize int64,
) ([]FileInfo, error) {

	results := make(chan FileInfo) // канал для передачи найденных файлов
	var wg sync.WaitGroup          // счётчик работающих горутин. WaitGroup  для ожидания завершения всех горутин

	// семафор то есть ограничение количества одновременно работающих горутин
	sem := make(chan struct{}, runtime.NumCPU()*16) //одновременно работает максимум NumCPU()*4
	// sem := make(chan struct{}, 8)

	// рекурсивная функция для обхода директорий
	// 	получает папку сканирует её если находит подпапки то вызывает себя снова
	var scanDir func(string)
	scanDir = func(dir string) {
		defer wg.Done() //defer - горутину закрыть в конце функции
		// когда горутина завершится то уменьшается счётчик WaitGroup

		// select {
		// case <-ctx.Done():
		// 	return
		// default:
		// }
		entries, err := os.ReadDir(dir)
		if err != nil {
			return //если доступа нет то пропускаем
		}

		for _, entry := range entries { //// перебираем все элементы директории
			// select { //проверка на отмену
			// case <-ctx.Done():
			// 	return
			// default:
			// }

			full := filepath.Join(dir, entry.Name()) //формируем путь к файлу/папке

			if entry.IsDir() { //если папка то есть директория
				name := entry.Name() // получаем имя папки
				if name == "Windows" || name == "Program Files" || name == "Program Files (x86)" {
					continue //скип этих папок тк они слишком большие комп виснет
				}

				wg.Add(1)           //запуск новой горутины и увеличиваем счётчик WaitGroup
				sem <- struct{}{}   //занимаем память в семафоре
				go func(p string) { //обход подпапки в новой горутине
					defer func() { <-sem }() //освобождаем место в семафоре когда горутина завершится
					scanDir(p)               // рекурсивно сканируем подпапку
				}(full)

			} else { // если элемент  файл то
				info, err := entry.Info()
				if err != nil { // Если инфа не получена то скип
					continue
				}
				// входит ли размер файла в заданный диапазон
				if info.Size() >= minSize && info.Size() <= maxSize {
					// select {

					// case
					results <- FileInfo{
						Path: full,
						Size: info.Size(),
					} // отправляем результат в канал
					// case <-ctx.Done(): // но также проверяем отмену
					// 	return

				}
			}
		}
	}
	// начинаем поиск
	wg.Add(1)
	go scanDir(root) //запуск поиска в корневой папке

	// закрываем канал когда все горутины завершились
	go func() {
		wg.Wait()
		close(results)
	}()

	var output []FileInfo // срез для хранения итогового результата
	// читаем данные из канала результатов
	for { //бесконечный цикл
		// select {
		// case <-ctx.Done():
		// 	return nil, ctx.Err() // если отмена то выходим
		// case
		file, ok := <-results // получаем очередной найденный файл
		if !ok {              // если канал закрыт то поиск завершён
			// сортировка от большего к меньш
			sort.Slice(output, func(i, j int) bool { //sort.Slice сортирует срез по заданному правилу
				return output[i].Size > output[j].Size
			})
			return output, nil
		}
		output = append(output, file)
	}
}
