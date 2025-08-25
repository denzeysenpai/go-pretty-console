package main

func Write(message ...any) {

}

func Warn(message ...any) {

}

func Info(message ...any) {

}

func Read[T any](message ...any) T {
	var s T
	return s
}
