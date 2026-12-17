package report

// monthNames and strs hold the document texts in Romanian, Russian and English.

var monthNames = map[string][12]string{
	"ro": {"ianuarie", "februarie", "martie", "aprilie", "mai", "iunie", "iulie", "august", "septembrie", "octombrie", "noiembrie", "decembrie"},
	"ru": {"январь", "февраль", "март", "апрель", "май", "июнь", "июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь"},
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
}

var strs = map[string]map[string]string{
	"ro": {
		"title_project": "Evidența banilor pe proiect", "title_company": "Evidența banilor — toată firma",
		"all_time": "Toată perioada", "made_on": "Generat pe", "page": "pagina",
		"client": "Client", "billed": "Facturat până acum", "paid": "Încasat", "remaining": "Rest de plată", "next_due": "Următoarea plată",
		"what_billed": "Ce s-a facturat", "item": "Pentru ce", "state": "Stare", "amount": "Suma",
		"price": "Prețul proiectului", "due": "termen", "extra": "Lucru în plus", "not_done": "se facturează când e gata", "done_on": "gata pe",
		"unpaid": "neachitat", "paid_state": "achitat", "monthly": "Plată lunară",
		"payments": "Încasări", "date": "Data", "for_what": "Pentru ce", "total_received": "Total încasat", "no_payments": "Nicio încasare.",
		"kind_advance": "Avans", "kind_payment": "Plată",
		"totals": "Totaluri", "currency": "Valuta", "received_period": "Încasat în perioadă", "remaining_now": "Rest de plată acum",
		"nothing": "Nicio încasare și nicio datorie în această perioadă.",
	},
	"ru": {
		"title_project": "Учёт денег по проекту", "title_company": "Учёт денег — вся компания",
		"all_time": "За всё время", "made_on": "Создано", "page": "страница",
		"client": "Клиент", "billed": "Выставлено", "paid": "Получено", "remaining": "Осталось оплатить", "next_due": "Следующий платёж",
		"what_billed": "За что выставлено", "item": "За что", "state": "Состояние", "amount": "Сумма",
		"price": "Цена проекта", "due": "срок", "extra": "Доп. работа", "not_done": "выставится после выполнения", "done_on": "готово",
		"unpaid": "не оплачено", "paid_state": "оплачено", "monthly": "Ежемесячный платёж",
		"payments": "Поступления", "date": "Дата", "for_what": "За что", "total_received": "Всего получено", "no_payments": "Поступлений нет.",
		"kind_advance": "Аванс", "kind_payment": "Платёж",
		"totals": "Итого", "currency": "Валюта", "received_period": "Получено за период", "remaining_now": "Осталось оплатить",
		"nothing": "За этот период нет ни поступлений, ни долгов.",
	},
	"en": {
		"title_project": "Project money records", "title_company": "Money records — whole company",
		"all_time": "All time", "made_on": "Made on", "page": "page",
		"client": "Client", "billed": "Billed so far", "paid": "Received", "remaining": "Still owed", "next_due": "Next payment",
		"what_billed": "What was billed", "item": "For", "state": "State", "amount": "Amount",
		"price": "Project price", "due": "due", "extra": "Extra work", "not_done": "billed when done", "done_on": "done on",
		"unpaid": "unpaid", "paid_state": "paid", "monthly": "Monthly payment",
		"payments": "Payments received", "date": "Date", "for_what": "For", "total_received": "Total received", "no_payments": "No payments.",
		"kind_advance": "Advance", "kind_payment": "Payment",
		"totals": "Totals", "currency": "Currency", "received_period": "Received in period", "remaining_now": "Still owed now",
		"nothing": "No payments and no debts in this period.",
	},
}
