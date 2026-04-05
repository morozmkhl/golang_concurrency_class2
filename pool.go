package main

import (
	"context"
	"fmt"
)

// ProcessWithPool выполняет все specs через пул из workers горутин.
//
// TODO — реализовать по требованиям из README:
//
//  1. workers >= 1. Иначе вернуть обычную ошибку (не ctx.Err()).
//  2. Если ctx уже отменён до начала работы — сразу вернуть (nil, ctx.Err()).
//  3. Порядок строк в возвращаемом срезе совпадает с порядком specs.
//  4. Работу и результаты передавать между горутинами через каналы (очередь заданий — через канал).
//  5. jobQueueCap — ёмкость канала заданий; 0 означает небуферизованный канал.
//     Подумайте, как отмена ctx влияет на поставщика и воркеров.
//  6. Если контекст отменяется до того, как обработаны все specs — вернуть (nil, ctx.Err()).
//     Уже запущенные Run() можно не прерывать.
func ProcessWithPool(ctx context.Context, specs []JobSpec, workers int, jobQueueCap int) ([]string, error) {
	_ = ctx
	_ = specs
	_ = workers
	_ = jobQueueCap
	return nil, fmt.Errorf("TODO: реализуйте ProcessWithPool")
}
