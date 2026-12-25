// Turkish: navigation, sidebar and search strings for /tr/.

const sidebar = [
  {
    text: 'Başlangıç',
    items: [
      { text: 'W-UI nedir', link: '/tr/' },
      { text: 'Kurulum', link: '/tr/guide/install' },
      { text: 'Kurulumdan sonra', link: '/tr/guide/after-install' },
      { text: 'İlk giriş', link: '/tr/guide/first-login' },
      { text: 'İlk tünel, ilk müşteri', link: '/tr/guide/first-steps' },
      { text: 'İstemci uygulamaları', link: '/tr/guide/client-apps' },
      { text: 'Sertifikalar', link: '/tr/guide/certificates' },
      { text: 'Güncelleme ve kaldırma', link: '/tr/guide/update' },
    ],
  },
  {
    text: 'Panel',
    items: [
      { text: 'Genel bakış', link: '/tr/panel/overview' },
      { text: 'Arayüzler', link: '/tr/panel/interfaces' },
      { text: 'Proxy protokolleri', link: '/tr/panel/proxies' },
      { text: 'Müşteriler', link: '/tr/panel/clients' },
      { text: 'Gruplar', link: '/tr/panel/groups' },
      { text: 'Ana makineler', link: '/tr/panel/hosts' },
      { text: 'Giden bağlantılar', link: '/tr/panel/outbounds' },
      { text: 'Yönlendirme', link: '/tr/panel/routing' },
      { text: 'Paylaşım', link: '/tr/panel/sharing' },
      { text: 'Düğümler', link: '/tr/panel/nodes' },
      { text: 'Ayarlar', link: '/tr/panel/settings' },
      { text: 'Bayiler', link: '/tr/panel/operators' },
      { text: 'Motor', link: '/tr/panel/engine' },
      { text: 'Abonelik sayfası', link: '/tr/panel/subscription' },
      { text: 'Telegram botu', link: '/tr/panel/telegram' },
    ],
  },
  {
    text: 'İşletim',
    items: [
      { text: 'Güvenlik', link: '/tr/operations/security' },
      { text: 'Reverse proxy', link: '/tr/operations/reverse-proxy' },
      { text: 'Portlar ve güvenlik duvarı', link: '/tr/operations/ports-firewall' },
      { text: 'Yedekleme ve geri yükleme', link: '/tr/operations/backup-restore' },
    ],
  },
  {
    text: 'Örnekler',
    collapsed: true,
    items: [
      { text: 'Tüm örnekler', link: '/tr/examples/' },
      { text: 'Alan adı için sertifika', link: '/tr/examples/ssl-domain' },
      { text: 'IP için sertifika', link: '/tr/examples/ssl-ip' },
      { text: 'Cloudflare ile joker sertifika', link: '/tr/examples/wildcard-cloudflare' },
      { text: 'Tüm trafik bir atlama üzerinden', link: '/tr/examples/hop-all-traffic' },
      { text: 'Cloudflare WARP giden bağlantısı', link: '/tr/examples/warp' },
      { text: 'Reklam ve BitTorrent engelleme', link: '/tr/examples/blocking-rules' },
      { text: 'Bölünmüş yönlendirme', link: '/tr/examples/split-routing' },
      { text: 'Telegram’a yedek alma', link: '/tr/examples/backup-telegram' },
      { text: 'cloud-init ile kurulum', link: '/tr/examples/cloud-init' },
      { text: 'Başka sunucuya taşıma', link: '/tr/examples/move-server' },
    ],
  },
  {
    text: 'Başvuru',
    items: [
      { text: 'w-ui menüsü', link: '/tr/reference/w-ui' },
      { text: 'wui ikili dosyası', link: '/tr/reference/wui' },
      { text: 'Yapılandırma', link: '/tr/reference/configuration' },
      { text: 'Veritabanı', link: '/tr/reference/database' },
      { text: 'API', link: '/tr/reference/api' },
      { text: 'Sınırlar nasıl uygulanır', link: '/tr/reference/how-it-works' },
      { text: 'Gizli taşıma yöntemleri', link: '/tr/reference/stealth' },
      { text: 'Hatalar', link: '/tr/reference/errors' },
    ],
  },
  {
    text: 'Yardım',
    items: [
      { text: 'Sık sorulan sorular', link: '/tr/help/faq' },
      { text: 'Sorun giderme', link: '/tr/help/troubleshooting' },
      { text: 'Başka bir panelden geçiş', link: '/tr/help/migration' },
      { text: 'Katkıda bulunma', link: '/tr/help/contributing' },
      { text: 'W-UI’yi destekleyin ❤️', link: '/tr/help/donate' },
    ],
  },
  {
    text: 'Geliştirme',
    collapsed: true,
    items: [
      { text: 'Mimari', link: '/tr/development/architecture' },
      { text: 'Sürüm kontrol listesi', link: '/tr/development/release-checklist' },
      { text: 'Kullanımdan kaldırma politikası', link: '/tr/development/deprecation-policy' },
      { text: 'main ve sürümleri koruma', link: '/tr/development/branch-protection' },
    ],
  },
]

export const locale = {
  label: 'Türkçe',
  lang: 'tr',
  link: '/tr/',
  themeConfig: {
    nav: [
      { text: 'Rehber', link: '/tr/guide/install', activeMatch: '^/tr/guide/' },
      { text: 'Panel', link: '/tr/panel/overview', activeMatch: '^/tr/panel/' },
      { text: 'Örnekler', link: '/tr/examples/', activeMatch: '^/tr/examples/' },
      { text: 'Başvuru', link: '/tr/reference/w-ui', activeMatch: '^/tr/(reference|operations|help)/' },
    ],
    sidebar: { '/tr/': sidebar },
    outline: { level: [2, 3], label: 'Bu sayfada' },
    docFooter: { prev: 'Önceki sayfa', next: 'Sonraki sayfa' },
    lastUpdated: { text: 'Son güncelleme' },
    returnToTopLabel: 'Başa dön',
    sidebarMenuLabel: 'Menü',
    darkModeSwitchLabel: 'Koyu tema',
    langMenuLabel: 'Dili değiştir',
    notFound: {
      title: 'Sayfa bulunamadı',
      quote: 'Bu adreste bir şey yok. Belki taşınmıştır.',
      linkText: 'Ana sayfaya dön',
    },
  },
}

export const search = {
  translations: {
    button: { buttonText: 'Ara', buttonAriaLabel: 'Ara' },
    modal: {
      displayDetails: 'Ayrıntıları göster',
      resetButtonTitle: 'Temizle',
      backButtonTitle: 'Kapat',
      noResultsText: 'Sonuç bulunamadı:',
      footer: { selectText: 'seç', navigateText: 'gez', closeText: 'kapat' },
    },
  },
}
