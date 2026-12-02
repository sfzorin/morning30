# Публикация morning30 в Google Play

Android App Bundle собирается для пакета `com.morning30.app`. Версия 1.0, код 1, минимальный API 26, целевой API 36. В **App bundle explorer** проверьте, свободен ли код 1 у этого пакета. Если он уже занят, для следующей сборки нужен больший код. [Целевой API в Google Play](https://support.google.com/googleplay/android-developer/answer/11926878)

## Карточка приложения

В **Main store listing** заполните поля из английской или русской карточки. Для каждой локали загрузите её `feature.png` в **Feature graphic** и изображения из папки `phone` в **Phone screenshots** по порядку номеров. Общий файл `icon.png` предназначен для **App icon**. Снимки сделаны в гостевой сессии Android-приложения. [English listing](en-US/listing.md) · [Русская карточка](ru-RU/listing.md) · [Форматы изображений](https://support.google.com/googleplay/android-developer/answer/9866151)

| Поле | Значение |
| --- | --- |
| Тип и категория | App · Health & Fitness |
| Цена и реклама | Бесплатно, рекламы в приложении нет |
| Контакт для пользователей | s.f.zorin@gmail.com |
| Сайт поддержки | https://morning30.com/support |
| Политика конфиденциальности | https://morning30.com/privacy |
| Запрос на удаление аккаунта | https://morning30.com/delete-account |

## Доступ для проверяющего

Текст для **App access** на английском.

> Tap **Continue without signing up** on the opening screen. A guest can start a workout, browse programs and exercises, change settings and delete the guest account. For the optional Health Connect integration, use an adult profile and a general fitness program. Finish a workout of at least one minute, tap the completion button and confirm the session in the Android dialog. Allow exercise writing when Health Connect requests permission. The saved session appears in Health Connect. A compatible Health Connect installation is required. Internet access is required for morning30.

## Health apps и Data safety

В **Health apps** укажите функции фитнеса и физической активности. Для доступа к Health Connect заявите запись данных **Exercise sessions**. Обоснование для проверяющего приведено ниже. [Форма Health apps](https://support.google.com/googleplay/android-developer/answer/14738291)

> Users can save a completed morning30 exercise session to their own Health Connect history. After the user confirms the session, morning30 writes its start and end time, exercise type and program title. The only requested health permission is WRITE_EXERCISE. Health Connect records are never read. The app skips health export for recognized child profiles and children's programs.

Укажите, что приложение собирает данные, передаёт данные по HTTPS и поддерживает удаление аккаунта. Заполните форму с учётом поведения сайта внутри приложения. [Правила заполнения Data safety](https://support.google.com/googleplay/android-developer/answer/10787469)

| Тип данных | Что передаётся и зачем |
| --- | --- |
| Personal info | ID гостя или аккаунта используется для хранения прогресса. Имя и e-mail при регистрации служат для управления аккаунтом. Дополнительные сведения профиля могут включать возраст. |
| Health and fitness | Даты и ход тренировок нужны для программы и календаря. По желанию пользователь вводит рост, вес, особенности здоровья и результаты упражнений для подбора программы. |
| Messages, Other user-generated content | Сообщения ИИ-тренеру, созданные пользователем планы и упражнения сохраняются для работы этих функций. Жалоба на ответ передаёт содержание ответа разработчику. |
| App activity | Выбранные программы, прогресс и пользовательские настройки нужны для продолжения занятий. |

Функция ИИ-тренера после согласия передаёт внешним ИИ-сервисам сообщения и историю чата, имя профиля, план, прогресс и введённые показатели. В полях **Shared** учтите эту передачу по затронутым типам данных. Исключение для обработки от имени разработчика применимо, если условия всех фактически подключённых поставщиков ему соответствуют. Выбранную пользователем запись в Health Connect рассмотрите как отдельную локальную передачу. Состав отправляемых сведений приведён в [политике morning30](https://morning30.com/privacy).

## Отправка сборки

1. Откройте нужный пакет в Play Console и проверьте издателя. В **App integrity → App signing** найдите **Upload key certificate**. Подпишите сборку соответствующим upload key по [инструкции Android](../../README.md). В выводе `jarsigner -verify` должна появиться строка `jar verified.`. Для новой карточки используйте загрузочный ключ, который владелец сохранит для следующих обновлений.
2. В **App signing key certificate** скопируйте SHA-256. Добавьте его в переменную GitHub Actions `ANDROID_CERT_SHA256` и запустите **Deploy**. Проверьте, что в [публичном assetlinks.json](https://morning30.com/.well-known/assetlinks.json) у пакета указан этот отпечаток.
3. Откройте **Internal testing → Create new release** и загрузите подписанный файл `apps/android/app/build/outputs/bundle/release/app-release.aab`. После обработки сверьте пакет и версию на экране с данными выше. Вставьте текст из раздела release notes соответствующего языка.
4. В **App content** укажите фактические возрастные группы с учётом детских программ для занятий с родителем. Заполните анкету IARC. В **Production** Play Console покажет, доступна ли отправка на проверку для данного аккаунта и выполнены ли применимые условия тестирования. [Требования к тестированию для новых личных аккаунтов](https://support.google.com/googleplay/android-developer/answer/14151465)
