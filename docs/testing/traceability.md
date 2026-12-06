# требование — тест

- треб 1: TestHTTPValidation, TestTextBoundaries — формат, обязательность и длина текста
- треб 2: TestParser — карта 15/16/17 цифр, телефон, неоднозначность и отсутствие фрагментов карты в телефоне
- треб 3: TestParser — block, unblock, unknown, регистр и конфликтующие просьбы
- треб 4: TestParser, TestDisabledClarification — неполные и неизвестные обращения требуют оператора, reason содержит причину
- треб 5: TestClarificationOnce, TestBankFailureAndDialogLimits — одно уточнение, ошибка базы, завершенный и истекший диалог
- треб 6: TestConcurrentLogging, TestWriteFailureAndRecovery — безопасный журнал и ответ об ошибке без реквизитов
- треб 7: TestUnexpectedFailureRecovery, TestWriteFailureAndRecovery — внутренний сбой, ошибка записи и следующий успешный запрос
- треб 8: TestLoad500PerMinute — 500 HTTP-запросов за минуту с тестовой проверкой и журналом
- треб 9: TestParser, TestHTTPServer — базовые примеры и контракт результата; оценка точности на реальном наборе не выполнена
- треб 10: TestConfiguration, сборка go build — конфигурация и сборка; повторяемость на другом компьютере не проверена
