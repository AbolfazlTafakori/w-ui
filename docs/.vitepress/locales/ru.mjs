// The Russian site: its sidebar, its navigation and the words VitePress
// writes around a page, and the search box's own.

const sidebar = [
  {
    text: 'Начало работы',
    items: [
      { text: 'Что такое W-UI', link: '/ru/' },
      { text: 'Установка', link: '/ru/guide/install' },
      { text: 'После установки', link: '/ru/guide/after-install' },
      { text: 'Первый вход', link: '/ru/guide/first-login' },
      { text: 'Первый туннель, первый клиент', link: '/ru/guide/first-steps' },
      { text: 'Клиентские приложения', link: '/ru/guide/client-apps' },
      { text: 'Сертификаты', link: '/ru/guide/certificates' },
      { text: 'Обновление и удаление', link: '/ru/guide/update' },
    ],
  },
  {
    text: 'Панель',
    items: [
      { text: 'Обзор', link: '/ru/panel/overview' },
      { text: 'Интерфейсы', link: '/ru/panel/interfaces' },
      { text: 'Прокси-протоколы', link: '/ru/panel/proxies' },
      { text: 'Клиенты', link: '/ru/panel/clients' },
      { text: 'Группы', link: '/ru/panel/groups' },
      { text: 'Хосты', link: '/ru/panel/hosts' },
      { text: 'Исходящие', link: '/ru/panel/outbounds' },
      { text: 'Маршрутизация', link: '/ru/panel/routing' },
      { text: 'Общий доступ', link: '/ru/panel/sharing' },
      { text: 'Узлы', link: '/ru/panel/nodes' },
      { text: 'Настройки', link: '/ru/panel/settings' },
      { text: 'Реселлеры', link: '/ru/panel/operators' },
      { text: 'Движок', link: '/ru/panel/engine' },
      { text: 'Страница подписки', link: '/ru/panel/subscription' },
      { text: 'Бот Telegram', link: '/ru/panel/telegram' },
    ],
  },
  {
    text: 'Эксплуатация',
    items: [
      { text: 'Безопасность', link: '/ru/operations/security' },
      { text: 'Обратный прокси', link: '/ru/operations/reverse-proxy' },
      { text: 'Порты и файрвол', link: '/ru/operations/ports-firewall' },
      { text: 'Резервное копирование и восстановление', link: '/ru/operations/backup-restore' },
    ],
  },
  {
    text: 'Примеры',
    collapsed: true,
    items: [
      { text: 'Все примеры', link: '/ru/examples/' },
      { text: 'Сертификат для домена', link: '/ru/examples/ssl-domain' },
      { text: 'Сертификат на IP', link: '/ru/examples/ssl-ip' },
      { text: 'Wildcard через Cloudflare', link: '/ru/examples/wildcard-cloudflare' },
      { text: 'Весь трафик через хоп', link: '/ru/examples/hop-all-traffic' },
      { text: 'Outbound Cloudflare WARP', link: '/ru/examples/warp' },
      { text: 'Блокировка рекламы и BitTorrent', link: '/ru/examples/blocking-rules' },
      { text: 'Раздельная маршрутизация', link: '/ru/examples/split-routing' },
      { text: 'Резервные копии в Telegram', link: '/ru/examples/backup-telegram' },
      { text: 'Установка через cloud-init', link: '/ru/examples/cloud-init' },
      { text: 'Перенос на другой сервер', link: '/ru/examples/move-server' },
    ],
  },
  {
    text: 'Справочник',
    items: [
      { text: 'Меню w-ui', link: '/ru/reference/w-ui' },
      { text: 'Бинарный файл wui', link: '/ru/reference/wui' },
      { text: 'Конфигурация', link: '/ru/reference/configuration' },
      { text: 'База данных', link: '/ru/reference/database' },
      { text: 'API', link: '/ru/reference/api' },
      { text: 'Как применяются ограничения', link: '/ru/reference/how-it-works' },
      { text: 'Скрытые транспорты', link: '/ru/reference/stealth' },
      { text: 'Ошибки', link: '/ru/reference/errors' },
    ],
  },
  {
    text: 'Помощь',
    items: [
      { text: 'Частые вопросы', link: '/ru/help/faq' },
      { text: 'Диагностика неполадок', link: '/ru/help/troubleshooting' },
      { text: 'Переход с другой панели', link: '/ru/help/migration' },
      { text: 'Участие в разработке', link: '/ru/help/contributing' },
      { text: 'Поддержать W-UI ❤️', link: '/ru/help/donate' },
    ],
  },
  {
    text: 'Разработка',
    collapsed: true,
    items: [
      { text: 'Архитектура', link: '/ru/development/architecture' },
      { text: 'Чек-лист релиза', link: '/ru/development/release-checklist' },
      { text: 'Политика вывода из эксплуатации', link: '/ru/development/deprecation-policy' },
      { text: 'Защита main и релизов', link: '/ru/development/branch-protection' },
    ],
  },
]

export const locale = {
  label: 'Русский',
  lang: 'ru',
  link: '/ru/',
  themeConfig: {
    nav: [
      { text: 'Руководство', link: '/ru/guide/install', activeMatch: '^/ru/guide/' },
      { text: 'Панель', link: '/ru/panel/overview', activeMatch: '^/ru/panel/' },
      { text: 'Примеры', link: '/ru/examples/', activeMatch: '^/ru/examples/' },
      { text: 'Справочник', link: '/ru/reference/w-ui', activeMatch: '^/ru/(reference|operations|help)/' },
    ],
    sidebar: { '/ru/': sidebar },
    outline: { level: [2, 3], label: 'На этой странице' },
    docFooter: { prev: 'Предыдущая страница', next: 'Следующая страница' },
    lastUpdated: { text: 'Последнее обновление' },
    returnToTopLabel: 'Наверх',
    sidebarMenuLabel: 'Меню',
    darkModeSwitchLabel: 'Тёмная тема',
    langMenuLabel: 'Сменить язык',
    notFound: {
      title: 'Страница не найдена',
      quote: 'По этому адресу ничего нет. Возможно, страницу переместили.',
      linkText: 'Вернуться на главную',
    },
  },
}

export const search = {
  translations: {
    button: { buttonText: 'Поиск', buttonAriaLabel: 'Поиск' },
    modal: {
      displayDetails: 'Показать подробности',
      resetButtonTitle: 'Очистить',
      backButtonTitle: 'Закрыть',
      noResultsText: 'Ничего не найдено по запросу',
      footer: { selectText: 'выбрать', navigateText: 'перейти', closeText: 'закрыть' },
    },
  },
}
