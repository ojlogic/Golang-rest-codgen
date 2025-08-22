package api

/*
#cgo CFLAGS:
#cgo LDFLAGS:
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

unsigned int i;
unsigned int argscharcount = 0;

char *ask_cow(char phrase[]) {
  int phrase_len = strlen(phrase);
  char *buf = (char *)malloc(sizeof(char) * (160 + (phrase_len + 2) * 3));
  strcpy(buf, " ");

  for (i = 0; i < phrase_len + 2; ++i) {
    strcat(buf, "_");
  }

  strcat(buf, "\n< ");
  strcat(buf, phrase);
  strcat(buf, " ");
  strcat(buf, ">\n ");

  for (i = 0; i < phrase_len + 2; ++i) {
    strcat(buf, "-");
  }
  strcat(buf, "\n");
  strcat(buf, "        \\   ^__^\n");
  strcat(buf, "         \\  (oo)\\_______\n");
  strcat(buf, "            (__)\\       )\\/\\\n");
  strcat(buf, "                ||----w |\n");
  strcat(buf, "                ||     ||\n");
  return buf;
}


*/
import "C"
import (
	"unsafe"
)


// Wrapper для вызова C-функции в Go
func CowSay(phrase string) string {
	// Преобразуем Go-строку в C-строку.
	cPhrase := C.CString(phrase)
	// Обеспечиваем освобождение памяти, выделенной для cPhrase, 
  // после завершения функции.
	defer C.free(unsafe.Pointer(cPhrase))

	// Вызываем C-функцию ask_cow с переданной C-строкой.
	cResult := C.ask_cow(cPhrase)
	// Проверяем, не произошла ли ошибка при выделении памяти в C-функции.
	if cResult == nil {
		return "Memory allocation failed" // Возвращаем сообщение об ошибке,
    //  если память не была выделена.
	}
	// Обеспечиваем освобождение памяти, выделенной для cResult, 
  // после завершения функции.
	defer C.free(unsafe.Pointer(cResult))
	
	// Преобразуем результат из C-строки обратно в Go-строку и возвращаем его.
	return C.GoString(cResult)
}

