# morning30 в App Store Connect

Для карточки **iOS App** выберите категорию **Health & Fitness**. Bundle ID проекта — `com.morning30.app`, версия — `1.0`, сборка — `1`, минимальная версия системы — iOS/iPadOS 16. Если в App Store Connect уже есть сборка этой версии с номером 1, следующей загрузке потребуется больший номер в `CURRENT_PROJECT_VERSION` проекта.

## English (U.S.)

| Field | Text |
| --- | --- |
| Name | morning30 |
| Subtitle | Guided home workouts |
| Keywords | exercise,training,routine,stretching,strength,timer,bodyweight,warmup,fitness |
| Support URL | https://morning30.com/support |
| Marketing URL | https://morning30.com/en/courses |
| Privacy Policy URL | https://morning30.com/privacy?lang=en |
| User Privacy Choices URL | https://morning30.com/delete-account?lang=en |

**Description**

Build a home workout routine, one day at a time. Choose a 30-day program for strength, mobility or a gentle morning warm-up. See what comes next, follow the exercise illustrations and use the timer and spoken cues to move at your own pace.

Adjust rounds, rest times and difficulty to fit your day. Your calendar keeps track of finished sessions so you can pick up where you left off. Start as a guest or create an account to keep your routine across devices.

Choose a daily reminder in Settings. With your permission, a completed personal workout can also be saved to Apple Health. The app uses an internet connection to load programs and save progress.

## Русский

| Поле | Текст |
| --- | --- |
| Название | morning30 |
| Подзаголовок | Домашние тренировки |
| Ключевые слова | зарядка,сила,растяжка,таймер,упражнения,разминка,фитнес,календарь |
| URL поддержки | https://morning30.com/support?lang=ru |
| Маркетинговый URL | https://morning30.com/ru/courses |
| URL политики конфиденциальности | https://morning30.com/privacy?lang=ru |
| URL управления данными | https://morning30.com/delete-account?lang=ru |

**Описание**

Выберите домашнюю программу на 30 дней — утреннюю разминку, силовые занятия или растяжку. Посмотрите, какие упражнения вас ждут. Иллюстрации показывают движения, а таймер и голосовые подсказки помогают держать темп.

Подстройте сложность, число кругов и отдых под своё расписание. Календарь отмечает завершённые занятия и помогает продолжить с нужного дня. Начните без регистрации или создайте аккаунт, чтобы заниматься с разных устройств.

В настройках можно выбрать время ежедневного напоминания. С вашего разрешения приложение может записать завершённую личную тренировку в «Здоровье». Для загрузки программы и сохранения прогресса требуется интернет.

## App Review Information

Если iOS-сборка предлагает войти в основной аккаунт через Google, перед отправкой проверьте, что пользователю также доступен равноценный способ входа, например Sign in with Apple. Он должен разрешать скрыть личную почту, ограничивать сбор данных именем и адресом почты и запрашивать согласие на сбор действий в рекламных целях, если такой сбор ведётся. [Правило Apple 4.8](https://developer.apple.com/app-store/review/guidelines/#login-services)

В **Sign-in required** укажите **No**. Гостю доступны каталог, тренировки и настройки. В **Notes** вставьте текст ниже. В **Contact Information** укажите действующие имя и телефон представителя команды и адрес `s.f.zorin@gmail.com`. Имя и телефон увидит команда проверки Apple.

> Tap “Continue without signing up” on the first screen. Tap “Skip” below the optional fitness profile, then tap “Start” on the home screen. During a workout, the screen stays awake and the player shows exercise cues and a timer. Open Settings and choose a time under Reminder to test local notifications. On a supported device, complete an adult workout lasting at least one minute to see the optional Apple Health write permission for Workouts. Child profiles and children's programs do not export workouts to Apple Health. In Settings, “Delete account” followed by “Yes, delete” removes the current account and its training data.

## App Privacy

В **App Privacy** выберите **Yes, we collect data from this app**. Данные сайта внутри приложения входят в ответы Apple. В проекте категории ниже связаны с аккаунтом, включая гостевой. Отметьте **App Functionality** для каждой. Для строк, помеченных «да», дополнительно выберите **Product Personalization**. Код проекта не использует рекламное отслеживание. Перед отправкой владелец сверяет ответы с условиями реально подключённых обработчиков и настройками журналов сервера. [Справочник Apple](https://developer.apple.com/app-store/app-privacy-details/)

| Data Type | Что хранится или передаётся | Product Personalization |
| --- | --- | --- |
| Name | Имя в профиле и контексте ИИ-тренера | Да |
| Email Address | Вход в зарегистрированный аккаунт | — |
| User ID | Внутренний идентификатор аккаунта для сохранения данных. При включённом входе с Google также хранится идентификатор пользователя Google, по которому приложение узнаёт его при следующем входе. | — |
| Health | Рост, вес и добровольно указанные ограничения | Да |
| Fitness | Занятия, результаты тестов и уровень для выбора нагрузки | Да |
| Other User Content | Свои упражнения, программы, переписка с ИИ-тренером | Да |
| Product Interaction | Выбранные программы и сохранённый прогресс | — |
| Other Data Types | Возраст, тип профиля, язык и настройки занятий | Да |

Для ИИ-тренера учитывайте сообщения и историю текущего диалога, имя, контекст текущей программы, выбранную фигуру, заполненные ответы профиля, индекс формы и прогресс, передаваемые настроенным поставщикам через OpenRouter после согласия. Локальное напоминание хранится на устройстве. Разрешение HealthKit позволяет только записывать тренировку. Включённый в сборку `PrivacyInfo.xcprivacy` также описывает использование `UserDefaults` для напоминания. [Справка Apple по манифестам](https://developer.apple.com/documentation/technotes/tn3183-adding-required-reason-api-entries-to-your-privacy-manifest)

## Снимки и загрузка

1. В **Apps** откройте карточку morning30 и страницу версии **1.0**. Выберите язык карточки. В **Previews and Screenshots** загрузите снимки соответствующего языка из папки `screenshots`. Имя файла содержит размер устройства и порядок показа. После загрузки появятся миниатюры тренировки и каталога. [Размеры снимков Apple](https://developer.apple.com/help/app-store-connect/reference/app-information/screenshot-specifications/)
2. В Xcode откройте `apps/ios/Morning30.xcodeproj`. Выберите проект **Morning30**, затем цель **Morning30** и вкладку **Signing & Capabilities**. В списке **Team** выберите команду Apple Developer, которой принадлежит `com.morning30.app`. Проверьте, что в списке возможностей есть **HealthKit**, а Xcode показывает созданный профиль подписи.
3. В качестве назначения сборки выберите **Any iOS Device (arm64)** и нажмите **Product → Archive**. Когда откроется **Organizer**, выберите новый подписанный архив, нажмите **Distribute App → App Store Connect** и дождитесь сообщения об успешной загрузке. [Инструкция Apple](https://developer.apple.com/documentation/xcode/distributing-your-app-for-beta-testing-and-releases)
4. После обработки сборки выберите её в разделе **Build** версии 1.0. В **App Information** заполните **Age Ratings** с учётом программ для здоровья, тренировок и открытого диалога с ИИ. Укажите правообладателя, подтвердите права на содержимое и контактные данные организации. В **Pricing and Availability** укажите цену и страны распространения по решению владельца. После заполнения обязательных полей версия доступна для **Add for Review**. [Отправка на проверку](https://developer.apple.com/help/app-store-connect/manage-submissions-to-app-review/submit-an-app/)
