package gui

import (
	"CheckFiles/scanner" //
	"os/exec"

	// "context"            // context используется для отмены поиска
	"fmt"     // fmt нужен для форматированного вывода строк
	"strconv" // преобразование строк в числа

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func StartGUI() {
	a := app.New() //a := app.NewWithID("com.checkfiles.app")

	a.Settings().SetTheme(&customTheme{})
	w := a.NewWindow("CheckFiles")

	dirEntry := widget.NewEntry()
	dirEntry.SetPlaceHolder("Путь к папке")

	minSizeEntry := widget.NewEntry()
	minSizeEntry.SetPlaceHolder("Мин. размер (Кбайты)")

	maxSizeEntry := widget.NewEntry()
	maxSizeEntry.SetPlaceHolder("Макс. размер (Кбайты)")

	var foundFiles []scanner.FileInfo

	fileList := widget.NewList(
		func() int { // сколько элементов нужно отобразить
			return len(foundFiles)
			// foundFiles это срез найденных файлов
			// len(foundFiles) возвращает колво элементов
		},
		func() fyne.CanvasObject { //шаблон элемента списка
			return widget.NewLabel("template") //создали тип лабел
		},
		func(i widget.ListItemID, o fyne.CanvasObject) { //обновляет содержимое элемента
			o.(*widget.Label).SetText( //// приводим CanvasObject к типу Label потому что создавали именно лабел
				// %s путь к файлу
				// %d размер файла
				fmt.Sprintf("%s — %d Кбайт",
					foundFiles[i].Path,
					foundFiles[i].Size/1024,
				),
			)
		},
	)
	fileList.OnSelected = func(id widget.ListItemID) { //OnSelected автоматически вызывается когда кликаем по элементу списка
		filePath := foundFiles[id].Path

		// открываем проводник винды и выделяем файл
		cmd := exec.Command("explorer", "/select,", filePath)
		err := cmd.Start()
		if err != nil {
			dialog.ShowError(err, w)
		}
	}

	//---------------------------------------------------------------------------------------

	// var cancel context.CancelFunc // фнкция отмены поиска

	chooseDirBtn := widget.NewButton("Выбрать папку", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil { // если произошла ошибка или закрыли окно
				return
			}
			dirEntry.SetText(uri.Path()) // устанавливаем выбранный путь в поле ввода
		}, w)
	})

	searchBtn := widget.NewButton("Поиск", func() {

		dir := dirEntry.Text
		minKB, err1 := strconv.ParseInt(minSizeEntry.Text, 10, 64)
		maxKB, err2 := strconv.ParseInt(maxSizeEntry.Text, 10, 64)

		if err1 != nil || err2 != nil {
			dialog.ShowInformation("Ошибка", "Неверный диапазон размеров", w)
			return
		}

		minSize := minKB * 1024
		maxSize := maxKB * 1024

		foundFiles = []scanner.FileInfo{}
		fileList.Refresh()

		go func() {

			files, err := scanner.FindFiles(dir, minSize, maxSize)
			if err != nil {
				fyne.Do(func() {
					dialog.ShowError(err, w)
				})
				return
			}

			fyne.Do(func() {

				if len(files) == 0 {
					dialog.ShowInformation("Результат", "Файлы не найдены", w)
					foundFiles = []scanner.FileInfo{}
					fileList.Refresh()
					return
				}

				foundFiles = files
				fileList.Refresh()

			})

		}()

	})

	// if err == context.Canceled {
	// 	fileList.SetText("Поиск отменён")
	// 	return
	// }

	// if len(files) == 0 {
	// 	fileList.SetText("Файлы не найдены")
	// 	return
	// }
	// // текст результата
	// text := ""
	// for _, f := range files {
	// 	text += fmt.Sprintf("%s — %d Кбайт\n", f.Path, f.Size/1024)
	// }
	// fileList.SetText(text) //вывод результата

	//отмена
	// cancelBtn := widget.NewButton("Отмена", func() {
	// 	if cancel != nil {
	// 		cancel()
	// 	}
	// })

	//---------------------------------------------------------------------------------------
	scroll := container.NewVScroll(fileList)
	scroll.SetMinSize(fyne.NewSize(800, 400))

	w.SetContent(container.NewVBox( //кладем в окно все кнопки поля и тп
		dirEntry,
		chooseDirBtn,
		minSizeEntry,
		maxSizeEntry,
		container.NewHBox(searchBtn),
		scroll,
	))

	w.Resize(fyne.NewSize(1000, 700))
	w.ShowAndRun() //запуск
}
