package com.morning30.app

import android.content.Context
import org.json.JSONObject
import java.util.Locale

internal object ReminderCopy {
    @JvmStatic fun forLanguage(context: Context, language: String?): Array<String> {
        val locale = language?.let(Locale::forLanguageTag) ?: context.resources.configuration.locales[0]
        val key = if (locale.language == "zh" &&
            (locale.script == "Hant" || locale.country in setOf("TW", "HK", "MO"))) "zh-hant" else locale.language
        val copy = context.assets.open("reminders.json").bufferedReader().use { JSONObject(it.readText()) }
        val text = copy.optJSONArray(key) ?: copy.getJSONArray("en")
        return arrayOf(text.getString(0), text.getString(1))
    }
}
