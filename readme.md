Рассматривал следующие варианты:

### Go-компоненты

Документ полностью собирается Go-кодом:

- Maroto;
- GxPDF.

Эти движки не получают HTML, для каждого из них написана отдельная, визуально похожая верстка договора

### HTML -> PDF внутри Go

Один и тот же готовый HTML получают:

- Folio;
- Bagme.

Оба работают внутри Go-процесса, без браузера и отдельного HTTP-сервиса

### HTML -> внешний движок

Тот же HTML получают:

- Chrome/Chromium;
- Gotenberg;
- LibreOffice.

Но уже не внутри Go-процесса

## Бенчмарк

### Окружение

```
OS:   macOS
Arch: arm64
CPU:  Apple M1
```

### Результаты

## Время генерации

| Генератор | 10 строк | 100 строк | 500 строк |
|---|---:|---:|---:|
| **Maroto** | **3.66 мс** | **7.77 мс** | **24.09 мс** |
| GxPDF | 19.88 мс | 146.07 мс | 871.20 мс |
| Folio | 9.21 мс | 92.77 мс | 1.43 с |
| Bagme | 32.42 мс | 207.10 мс | 1.06 с |
| Gotenberg | 130.49 мс | 386.29 мс | 733.63 мс |
| Chrome | 3.57 с | 2.50 с | 2.70 с |
| LibreOffice | 3.57 с | 2.41 с | 2.54 с |

## Размер готового PDF

| Генератор | 10 строк | 100 строк | 500 строк |
|---|---:|---:|---:|
| Maroto | 74.58 KiB | 404.0 KiB | 1869 KiB |
| GxPDF | 427.6 KiB | 2989 KiB | 12395 KiB |
| Folio | 24.50 KiB | 59.28 KiB | 213.9 KiB |
| **Bagme** | **17.08 KiB** | **40.11 KiB** | **140.3 KiB** |
| Gotenberg | 39.94 KiB | 69.08 KiB | 199.5 KiB |
| Chrome | 114.7 KiB | 319.9 KiB | 1245 KiB |
| LibreOffice | 100.4 KiB | 324.8 KiB | 1338 KiB |

## Выделение памяти

| Генератор | 10 строк | 100 строк | 500 строк |
|---|---:|---:|---:|
| Maroto | 7.75 MB | 11.90 MB | 31.82 MB |
| GxPDF | 6.66 MB | 50.18 MB | 303.47 MB |
| Folio | 11.98 MB | 142.74 MB | 2321.13 MB |
| Bagme | 25.71 MB | 165.65 MB | 791.57 MB |
| Gotenberg | 0.17 MB | 0.54 MB | 2.02 MB |
| Chrome | 0.19 MB | 0.62 MB | 2.51 MB |
| LibreOffice | 0.28 MB | 0.73 MB | 2.71 MB |

> ВАЖНО!
> Для Chrome, Gotenberg и LibreOffice B/op отражает только память Go-процесса.
> Память внешнего браузера, контейнера или процесса LibreOffice сюда не входит.

## Количество аллокаций

| Генератор | 10 строк | 100 строк | 500 строк |
|---|---:|---:|---:|
| Maroto | 15 543 | 73 187 | 329 696 |
| GxPDF | 20 532 | 141 535 | 1 062 989 |
| Folio | 57 787 | 795 631 | 12 637 528 |
| Bagme | 181 625 | 1 125 785 | 5 330 667 |
| Gotenberg | 719 | 4 776 | 23 024 |
| Chrome | 678 | 4 728 | 22 969 |
| LibreOffice | 1 496 | 5 549 | 23 794 |


# Анализ

## Maroto

Maroto показал неплохой результат во всех трех сценариях:

```
10 строк:   3.66 мс
100 строк:  7.77 мс
500 строк: 24.09 мс
```

Рост времени близок к линейному и остается предсказуемым, но генерация из GO кода остается неудобной, нужны тесты для разных вариантов документов (когда что и как переходит на следующую страницу).

### Плюсы

- самая высокая скорость;
- один Go-бинарник;
- нет внешних процессов;
- подходит для высокой нагрузки.

### Минусы

- шаблон описывается Go-кодом;
- изменение формы требует изменения кода и релиза;
- размер PDF выше, чем у HTML-движков;
- верстать вообще не удобно.

### Вывод

Лучший кандидат для:

- чеков;
- квитанций;
- счетов;
- актов;
- фиксированных печатных форм, длинной до 1 страницы.

---

## GxPDF

GxPDF заметно уступает Maroto:

```
10 строк:   19.88 мс
100 строк: 146.07 мс
500 строк: 871.20 мс
```

Также наблюдается большой размер готового PDF:

```
500 строк: 12.4 MB
```

И значительный объем аллокаций:

```
500 строк:
303 MB/op
1 062 989 allocs/op
```

### Вывод

В текущем виде использовать как основной генератор не рекомендуется.

Перед повторной оценкой стоит проверить:

- встраивается ли шрифт один раз;
- не создаются ли стили и ресурсы для каждой строки;
- можно ли переиспользовать настройки документа.

---

## Folio

Folio показывает хороший результат на маленьком документе:

```text
10 строк: 9.21 мс
```

Но на больших таблицах производительность резко падает:

```text
100 строк: 92.77 мс
500 строк: 1.43 с
```

Особенно заметна нагрузка на память:

```text
500 строк:
2.32 GB/op
12 637 528 allocs/op
```

### Вывод

Подходит для небольших документов.

Для таблиц на сотни строк использовать рискованно из-за высокой нагрузки на GC и нелинейного роста времени.

---

## Bagme

Bagme медленнее Folio на маленьких документах, но лучше масштабируется на 500 строк + наблюдается проблема на шрифтах с кириилицей (не генерит):

```
10 строк:   32.42 мс
100 строк: 207.10 мс
500 строк:   1.06 с
```

При этом Bagme создает самые компактные PDF:

```
10 строк:   17.08 KiB
100 строк:  40.11 KiB
500 строк: 140.3 KiB
```

### Вывод

Интересный Go вариант, но перед production-использованием нужно проверить:

- кириллицу и встраивание шрифтов;
- поведение на многостраничных документах.

---

## Gotenberg

Gotenberg заметно медленнее Maroto:

```
10 строк:  130.49 мс
100 строк: 386.29 мс
500 строк: 733.63 мс
```

Но он дает стабильную HTML/CSS-верстку и хорошо масштабируется относительно размера документа.

### Плюсы

- полноценный HTML/CSS;
- удобные шаблоны;
- простые таблицы;
- удобная поддержка договоров;
- отдельное масштабирование контейнера;
- компактные PDF.

### Минусы

- HTTP-вызов;
- отдельный контейнер;
- Chromium потребляет дополнительную память;
- ниже скорость;
- требуется инфраструктура и мониторинг.

### Вывод

Лучший практический вариант для:

- договоров;
- выписок;
- справок;
- сложных многостраничных документов;
- шаблонов, которые часто меняются.

---

## Chrome

Chrome запускается заново для каждой операции, поэтому результат почти полностью определяется холодным стартом:

```
10 строк:  3.57 с
100 строк: 2.50 с
500 строк: 2.70 с
```

Документ на 10 строк оказался медленнее документа на 500 строк. Это показывает, что основное время уходит не на верстку, а на:

```
запуск процесса
+ загрузку Chromium
+ открытие страницы
+ завершение процесса
```

### Вывод

Текущий адаптер нельзя использовать для оценки производительности Chrome. Нужно переписать бенчмарк, но не думаю, что стоит уделять время, есть готенберг, который лучше работает

---

## LibreOffice

LibreOffice показывает ту же проблему:

```
10 строк:  3.57 с
100 строк: 2.41 с
500 строк: 2.54 с
```

Основное время уходит на:

```
запуск soffice
+ загрузку библиотек
+ конвертацию
+ завершение процесса
```

---

# Сравнение вариантов

## Для чеков и фиксированных форм

Рекомендуемый вариант:

```
Maroto
```

Причины:

- самая высокая скорость;
- нет внешних зависимостей;
- предсказуемое масштабирование;
- удобно для фиксированной структуры.

## Для договоров

Рекомендуемый вариант:

```text
HTML templates + Gotenberg
```

Причины:

- удобная поддержка длинного текста;
- верстка из HTML/CSS;
- проще менять шаблоны;
- хорошо работают многостраничные таблицы;
- генератор можно масштабировать отдельно.


# Результаты бенчмарка
```
goos: darwin
goarch: arm64
pkg: pdf_builder_bench
cpu: Apple M1
BenchmarkDataToPDF
BenchmarkDataToPDF/марото
BenchmarkDataToPDF/марото/rows_10
BenchmarkDataToPDF/марото/rows_10-8       	     308	   3692646 ns/op	        74.58 KiB/pdf	 7750922 B/op	   15543 allocs/op
BenchmarkDataToPDF/марото/rows_100
BenchmarkDataToPDF/марото/rows_100-8               	     157	   7364375 ns/op	       404.0 KiB/pdf	11901980 B/op	   73187 allocs/op
BenchmarkDataToPDF/марото/rows_500
BenchmarkDataToPDF/марото/rows_500-8               	      48	  24359685 ns/op	      1869 KiB/pdf	31821405 B/op	  329696 allocs/op
BenchmarkDataToPDF/гхпдф
BenchmarkDataToPDF/гхпдф/rows_10
BenchmarkDataToPDF/гхпдф/rows_10-8                 	      60	  19566769 ns/op	       427.6 KiB/pdf	 6663401 B/op	   20532 allocs/op
BenchmarkDataToPDF/гхпдф/rows_100
BenchmarkDataToPDF/гхпдф/rows_100-8                	       7	 146521631 ns/op	      2989 KiB/pdf	50178637 B/op	  141532 allocs/op
BenchmarkDataToPDF/гхпдф/rows_500
BenchmarkDataToPDF/гхпдф/rows_500-8                	       2	 838392125 ns/op	     12395 KiB/pdf	303472656 B/op	 1062985 allocs/op
BenchmarkDataToPDF/фолио
BenchmarkDataToPDF/фолио/rows_10
BenchmarkDataToPDF/фолио/rows_10-8                 	     145	   9312795 ns/op	        24.50 KiB/pdf	11983150 B/op	   57787 allocs/op
BenchmarkDataToPDF/фолио/rows_100
BenchmarkDataToPDF/фолио/rows_100-8                	      12	  91254403 ns/op	        59.28 KiB/pdf	142735855 B/op	  795626 allocs/op
BenchmarkDataToPDF/фолио/rows_500
BenchmarkDataToPDF/фолио/rows_500-8                	       1	1422594333 ns/op	       213.9 KiB/pdf	2321134080 B/op	12637531 allocs/op
BenchmarkDataToPDF/bagme
BenchmarkDataToPDF/bagme/rows_10
BenchmarkDataToPDF/bagme/rows_10-8                 	      34	  30614642 ns/op	        17.08 KiB/pdf	25704860 B/op	  181628 allocs/op
BenchmarkDataToPDF/bagme/rows_100
BenchmarkDataToPDF/bagme/rows_100-8                	       6	 206144403 ns/op	        40.11 KiB/pdf	165996240 B/op	 1125803 allocs/op
BenchmarkDataToPDF/bagme/rows_500
BenchmarkDataToPDF/bagme/rows_500-8                	       2	 986782666 ns/op	       140.3 KiB/pdf	790011804 B/op	 5330625 allocs/op
BenchmarkDataToPDF/хром
BenchmarkDataToPDF/хром/rows_10
BenchmarkDataToPDF/хром/rows_10-8                  	       1	2956752500 ns/op	       114.7 KiB/pdf	  189968 B/op	     679 allocs/op
BenchmarkDataToPDF/хром/rows_100
BenchmarkDataToPDF/хром/rows_100-8                 	       1	2347474917 ns/op	       319.9 KiB/pdf	  621168 B/op	    4728 allocs/op
BenchmarkDataToPDF/хром/rows_500
BenchmarkDataToPDF/хром/rows_500-8                 	       1	2572021625 ns/op	      1245 KiB/pdf	 2512800 B/op	   22973 allocs/op
BenchmarkDataToPDF/готенберг
BenchmarkDataToPDF/готенберг/rows_10
BenchmarkDataToPDF/готенберг/rows_10-8             	      12	  89279778 ns/op	        39.94 KiB/pdf	  170756 B/op	     718 allocs/op
BenchmarkDataToPDF/готенберг/rows_100
BenchmarkDataToPDF/готенберг/rows_100-8            	       8	 143481422 ns/op	        69.08 KiB/pdf	  545300 B/op	    4776 allocs/op
BenchmarkDataToPDF/готенберг/rows_500
BenchmarkDataToPDF/готенберг/rows_500-8            	       4	 319271344 ns/op	       199.5 KiB/pdf	 2024232 B/op	   23026 allocs/op
BenchmarkDataToPDF/либреоффис
BenchmarkDataToPDF/либреоффис/rows_10
BenchmarkDataToPDF/либреоффис/rows_10-8            	       1	2455170083 ns/op	       100.4 KiB/pdf	  276232 B/op	    1495 allocs/op
BenchmarkDataToPDF/либреоффис/rows_100
BenchmarkDataToPDF/либреоффис/rows_100-8           	       1	1978962291 ns/op	       324.8 KiB/pdf	  733848 B/op	    5551 allocs/op
BenchmarkDataToPDF/либреоффис/rows_500
BenchmarkDataToPDF/либреоффис/rows_500-8           	       1	2381660333 ns/op	      1338 KiB/pdf	 2714600 B/op	   23794 allocs/op
PASS

Process finished with the exit code 0

```

Результаты Invoice из docx 
```
goos: darwin
goarch: arm64
pkg: pdf_builder_bench
cpu: Apple M1
BenchmarkDocXToPDF
BenchmarkDocXToPDF/марото
BenchmarkDocXToPDF/марото/docs_1
BenchmarkDocXToPDF/марото/docs_1-8        	      74	  15929408 ns/op	        39.07 KiB/pdf	13775171 B/op	   52735 allocs/op
BenchmarkDocXToPDF/марото/docs_5
BenchmarkDocXToPDF/марото/docs_5-8        	      14	  77207071 ns/op	        39.07 KiB/pdf	68875546 B/op	  263672 allocs/op
BenchmarkDocXToPDF/марото/docs_10
BenchmarkDocXToPDF/марото/docs_10-8       	       7	 155576113 ns/op	        39.07 KiB/pdf	137752260 B/op	  527359 allocs/op
BenchmarkDocXToPDF/марото/docs_50
BenchmarkDocXToPDF/марото/docs_50-8       	       2	 772880375 ns/op	        39.07 KiB/pdf	688752600 B/op	 2636697 allocs/op
BenchmarkDocXToPDF/готенберг
BenchmarkDocXToPDF/готенберг/docs_1
BenchmarkDocXToPDF/готенберг/docs_1-8                  	       4	 477138521 ns/op	        58.15 KiB/pdf	 8336806 B/op	   55910 allocs/op
BenchmarkDocXToPDF/готенберг/docs_5
BenchmarkDocXToPDF/готенберг/docs_5-8                  	       1	1634385209 ns/op	        58.15 KiB/pdf	41531832 B/op	  279527 allocs/op
BenchmarkDocXToPDF/готенберг/docs_10
BenchmarkDocXToPDF/готенберг/docs_10-8                 	       1	3430172792 ns/op	        58.15 KiB/pdf	82693256 B/op	  558980 allocs/op
BenchmarkDocXToPDF/готенберг/docs_50
BenchmarkDocXToPDF/готенберг/docs_50-8                 	       1	17717813958 ns/op	        58.15 KiB/pdf	411813912 B/op	 2794909 allocs/op
BenchmarkDocXToPDF/либреоффис
BenchmarkDocXToPDF/либреоффис/docs_1
BenchmarkDocXToPDF/либреоффис/docs_1-8                 	       1	6014335375 ns/op	        89.12 KiB/pdf	 8300256 B/op	   56682 allocs/op
BenchmarkDocXToPDF/либреоффис/docs_5
BenchmarkDocXToPDF/либреоффис/docs_5-8                 	       1	16567511042 ns/op	        89.12 KiB/pdf	41356512 B/op	  283398 allocs/op
BenchmarkDocXToPDF/либреоффис/docs_10
BenchmarkDocXToPDF/либреоффис/docs_10-8                	       1	31847630458 ns/op	        89.12 KiB/pdf	82261288 B/op	  566694 allocs/op
BenchmarkDocXToPDF/либреоффис/docs_50
BenchmarkDocXToPDF/либреоффис/docs_50-8                	       1	159250775917 ns/op	        89.12 KiB/pdf	409414672 B/op	 2833557 allocs/op
PASS
```


Результаты Invoice из html
```
goos: darwin
goarch: arm64
pkg: pdf_builder_bench
cpu: Apple M1
BenchmarkDocXToPDF
BenchmarkDocXToPDF/марото
BenchmarkDocXToPDF/марото/docs_1
BenchmarkDocXToPDF/марото/docs_1-8        	      74	  15929408 ns/op	        39.07 KiB/pdf	13775171 B/op	   52735 allocs/op
BenchmarkDocXToPDF/марото/docs_5
BenchmarkDocXToPDF/марото/docs_5-8        	      14	  77207071 ns/op	        39.07 KiB/pdf	68875546 B/op	  263672 allocs/op
BenchmarkDocXToPDF/марото/docs_10
BenchmarkDocXToPDF/марото/docs_10-8       	       7	 155576113 ns/op	        39.07 KiB/pdf	137752260 B/op	  527359 allocs/op
BenchmarkDocXToPDF/марото/docs_50
BenchmarkDocXToPDF/марото/docs_50-8       	       2	 772880375 ns/op	        39.07 KiB/pdf	688752600 B/op	 2636697 allocs/op
BenchmarkDocXToPDF/готенберг
BenchmarkDocXToPDF/готенберг/docs_1
BenchmarkDocXToPDF/готенберг/docs_1-8                  	       4	 477138521 ns/op	        58.15 KiB/pdf	 8336806 B/op	   55910 allocs/op
BenchmarkDocXToPDF/готенберг/docs_5
BenchmarkDocXToPDF/готенберг/docs_5-8                  	       1	1634385209 ns/op	        58.15 KiB/pdf	41531832 B/op	  279527 allocs/op
BenchmarkDocXToPDF/готенберг/docs_10
BenchmarkDocXToPDF/готенберг/docs_10-8                 	       1	3430172792 ns/op	        58.15 KiB/pdf	82693256 B/op	  558980 allocs/op
BenchmarkDocXToPDF/готенберг/docs_50
BenchmarkDocXToPDF/готенберг/docs_50-8                 	       1	17717813958 ns/op	        58.15 KiB/pdf	411813912 B/op	 2794909 allocs/op
BenchmarkDocXToPDF/либреоффис
BenchmarkDocXToPDF/либреоффис/docs_1
BenchmarkDocXToPDF/либреоффис/docs_1-8                 	       1	6014335375 ns/op	        89.12 KiB/pdf	 8300256 B/op	   56682 allocs/op
BenchmarkDocXToPDF/либреоффис/docs_5
BenchmarkDocXToPDF/либреоффис/docs_5-8                 	       1	16567511042 ns/op	        89.12 KiB/pdf	41356512 B/op	  283398 allocs/op
BenchmarkDocXToPDF/либреоффис/docs_10
BenchmarkDocXToPDF/либреоффис/docs_10-8                	       1	31847630458 ns/op	        89.12 KiB/pdf	82261288 B/op	  566694 allocs/op
BenchmarkDocXToPDF/либреоффис/docs_50
BenchmarkDocXToPDF/либреоффис/docs_50-8                	       1	159250775917 ns/op	        89.12 KiB/pdf	409414672 B/op	 2833557 allocs/op
PASS
```


```
BenchmarkInvoiceToPDF/готенберг
BenchmarkInvoiceToPDF/готенберг/docs_1
BenchmarkInvoiceToPDF/готенберг/docs_1-8                  	       8	 125124391 ns/op	        36.55 KiB/pdf	 2075792 B/op	   21373 allocs/op
BenchmarkInvoiceToPDF/готенберг/docs_5
BenchmarkInvoiceToPDF/готенберг/docs_5-8                  	       2	 615052396 ns/op	        36.55 KiB/pdf	10441180 B/op	  106877 allocs/op
BenchmarkInvoiceToPDF/готенберг/docs_10
BenchmarkInvoiceToPDF/готенберг/docs_10-8                 	       1	1309547042 ns/op	        36.55 KiB/pdf	20783896 B/op	  213746 allocs/op
BenchmarkInvoiceToPDF/готенберг/docs_50
BenchmarkInvoiceToPDF/готенберг/docs_50-8                 	       1	6546346917 ns/op	        36.55 KiB/pdf	104038704 B/op	 1068787 allocs/op
BenchmarkInvoiceToPDF/либреоффис
BenchmarkInvoiceToPDF/либреоффис/docs_1
BenchmarkInvoiceToPDF/либреоффис/docs_1-8                 	       1	3920457709 ns/op	        53.88 KiB/pdf	 2113840 B/op	   22140 allocs/op
BenchmarkInvoiceToPDF/либреоффис/docs_5
BenchmarkInvoiceToPDF/либреоффис/docs_5-8                 	       1	14052631834 ns/op	        53.88 KiB/pdf	10564688 B/op	  110691 allocs/op
BenchmarkInvoiceToPDF/либреоффис/docs_10
BenchmarkInvoiceToPDF/либреоффис/docs_10-8                	       1	27814801125 ns/op	        53.88 KiB/pdf	21126592 B/op	  221375 allocs/op
BenchmarkInvoiceToPDF/либреоффис/docs_50
BenchmarkInvoiceToPDF/либреоффис/docs_50-8                	       1	140976484959 ns/op	        53.88 KiB/pdf	105646648 B/op	 1106905 allocs/op
BenchmarkInvoiceToPDF/хром
BenchmarkInvoiceToPDF/хром/docs_1
BenchmarkInvoiceToPDF/хром/docs_1-8          	       1	9861830708 ns/op	        94.87 KiB/pdf	 2070312 B/op	   21535 allocs/op
BenchmarkInvoiceToPDF/хром/docs_5
BenchmarkInvoiceToPDF/хром/docs_5-8          	       1	12753039125 ns/op	        94.87 KiB/pdf	10254152 B/op	  106591 allocs/op
BenchmarkInvoiceToPDF/хром/docs_10
BenchmarkInvoiceToPDF/хром/docs_10-8 ————————— FAIL 10 из 10 попыток из-за нехватки памяти signal: killed: [37724:10710423:0618/072926.967231:ERROR:net/socket/ssl_client_socket_impl.cc:944] handshake failed; returned -1, SSL error code 1, net_error -3
BenchmarkInvoiceToPDF/хром/docs_50
BenchmarkInvoiceToPDF/хром/docs_50-8         	       1	125319862917 ns/op	        94.87 KiB/pdf	102518880 B/op	 1065836 allocs/op
```



