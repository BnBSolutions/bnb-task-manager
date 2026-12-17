package telegram

// texts holds every notification template in Romanian, Russian and English.
// Values passed into templates are HTML-escaped before formatting.
var texts = map[string]map[string]string{
	"ro": {
		"new_task":              "🆕 <b>Task nou</b> în proiectul <b>%s</b>:\n%s",
		"new_task_client":       "🆕 Am adăugat un task nou în proiectul <b>%s</b>:\n%s",
		"proposal":              "💡 <b>Propunere de la client</b> (%s) în <b>%s</b>:\n%s\n\nAprob-o din aplicație: %s",
		"question":              "❓ <b>Întrebare de la client</b> (%s) în <b>%s</b>:\n%s\n\n%s",
		"answer_client":         "💬 Răspuns nou în proiectul <b>%s</b>:\n%s",
		"stage_client":          "🚀 Proiectul <b>%s</b> a trecut la etapa: <b>%s</b>",
		"late":                  "⏰ <b>Task întârziat</b> în <b>%s</b>: %s (planificat pe %s)",
		"overdue":               "💸 <b>Plată restantă</b>: %s (%s) are de achitat %s, termen %s",
		"morning_head":          "☀️ <b>Bună dimineața!</b> Azi, %s: %d taskuri, %s planificate.",
		"morning_late":          "⏰ Întârziate: %d",
		"morning_late_projects": "🚨 Proiecte întârziate: %d",
		"project_late":          "🚨 <b>Proiect întârziat</b>: <b>%s</b>. Termenul era %s, acum e la etapa: %s",
		"project_soon":          "⏳ <b>Termenul se apropie</b>: proiectul <b>%s</b> trebuie gata pe %s (acum: %s)",
		"morning_none":          "Nu e nimic planificat pentru azi.",
		"linked_user":           "✅ Gata, %s! De acum primești notificările BNB Innovate aici.",
		"linked_client":         "✅ Gata, %s! De acum primești aici noutățile despre proiectul tău.",
		"link_invalid":          "Linkul nu mai este valabil. Generează unul nou din aplicație.",
		"start_help":            "Bună! Ca să primești notificări, deschide linkul de conectare din aplicația BNB Innovate.",
		"stopped":               "Notificările au fost oprite.",
	},
	"ru": {
		"new_task":              "🆕 <b>Новая задача</b> в проекте <b>%s</b>:\n%s",
		"new_task_client":       "🆕 В проект <b>%s</b> добавлена новая задача:\n%s",
		"proposal":              "💡 <b>Предложение от клиента</b> (%s) в <b>%s</b>:\n%s\n\nОдобрите в приложении: %s",
		"question":              "❓ <b>Вопрос от клиента</b> (%s) в <b>%s</b>:\n%s\n\n%s",
		"answer_client":         "💬 Новый ответ в проекте <b>%s</b>:\n%s",
		"stage_client":          "🚀 Проект <b>%s</b> перешёл на этап: <b>%s</b>",
		"late":                  "⏰ <b>Просроченная задача</b> в <b>%s</b>: %s (план на %s)",
		"overdue":               "💸 <b>Просроченный платёж</b>: %s (%s) должен %s, срок %s",
		"morning_head":          "☀️ <b>Доброе утро!</b> Сегодня, %s: задач %d, запланировано %s.",
		"morning_late":          "⏰ Просрочено: %d",
		"morning_late_projects": "🚨 Просроченные проекты: %d",
		"project_late":          "🚨 <b>Проект просрочен</b>: <b>%s</b>. Срок был %s, сейчас этап: %s",
		"project_soon":          "⏳ <b>Срок приближается</b>: проект <b>%s</b> должен быть готов %s (сейчас: %s)",
		"morning_none":          "На сегодня ничего не запланировано.",
		"linked_user":           "✅ Готово, %s! Теперь уведомления BNB Innovate приходят сюда.",
		"linked_client":         "✅ Готово, %s! Теперь новости о вашем проекте приходят сюда.",
		"link_invalid":          "Ссылка больше не действует. Создайте новую в приложении.",
		"start_help":            "Здравствуйте! Чтобы получать уведомления, откройте ссылку подключения из приложения BNB Innovate.",
		"stopped":               "Уведомления отключены.",
	},
	"en": {
		"new_task":              "🆕 <b>New task</b> in <b>%s</b>:\n%s",
		"new_task_client":       "🆕 A new task was added to <b>%s</b>:\n%s",
		"proposal":              "💡 <b>Client proposal</b> (%s) in <b>%s</b>:\n%s\n\nApprove it in the app: %s",
		"question":              "❓ <b>Client question</b> (%s) in <b>%s</b>:\n%s\n\n%s",
		"answer_client":         "💬 New reply in <b>%s</b>:\n%s",
		"stage_client":          "🚀 Project <b>%s</b> moved to stage: <b>%s</b>",
		"late":                  "⏰ <b>Late task</b> in <b>%s</b>: %s (planned for %s)",
		"overdue":               "💸 <b>Overdue payment</b>: %s (%s) still owes %s, due %s",
		"morning_head":          "☀️ <b>Good morning!</b> Today, %s: %d tasks, %s planned.",
		"morning_late":          "⏰ Late: %d",
		"morning_late_projects": "🚨 Late projects: %d",
		"project_late":          "🚨 <b>Project late</b>: <b>%s</b>. The deadline was %s, now at stage: %s",
		"project_soon":          "⏳ <b>Deadline coming up</b>: project <b>%s</b> is due %s (now: %s)",
		"morning_none":          "Nothing is planned for today.",
		"linked_user":           "✅ Done, %s! BNB Innovate notifications will arrive here.",
		"linked_client":         "✅ Done, %s! News about your project will arrive here.",
		"link_invalid":          "This link is no longer valid. Create a new one in the app.",
		"start_help":            "Hello! To get notifications, open the connect link from the BNB Innovate app.",
		"stopped":               "Notifications are turned off.",
	},
}

var stageNames = map[string]map[string]string{
	"ro": {"tz": "TZ (specificație)", "production": "Producție", "deploy": "Postare", "testing": "Testare", "handover": "Predare", "maintenance": "Mentenanță"},
	"ru": {"tz": "ТЗ", "production": "Разработка", "deploy": "Публикация", "testing": "Тестирование", "handover": "Сдача", "maintenance": "Поддержка"},
	"en": {"tz": "Specification", "production": "Production", "deploy": "Deploy", "testing": "Testing", "handover": "Handover", "maintenance": "Maintenance"},
}

func text(lang, key string) string {
	if t, ok := texts[lang][key]; ok {
		return t
	}
	return texts["ro"][key]
}

func stageName(lang, stage string) string {
	if s, ok := stageNames[lang][stage]; ok {
		return s
	}
	return stage
}
