// Simplified Chinese: the site's locale and its search box translations.

const zhSidebar = [
  {
    text: '入门',
    items: [
      { text: 'W-UI 是什么', link: '/zh/' },
      { text: '安装', link: '/zh/guide/install' },
      { text: '安装之后', link: '/zh/guide/after-install' },
      { text: '首次登录', link: '/zh/guide/first-login' },
      { text: '第一个隧道，第一个客户', link: '/zh/guide/first-steps' },
      { text: '客户端应用', link: '/zh/guide/client-apps' },
      { text: '证书', link: '/zh/guide/certificates' },
      { text: '更新与卸载', link: '/zh/guide/update' },
    ],
  },
  {
    text: '面板',
    items: [
      { text: '概览', link: '/zh/panel/overview' },
      { text: '接口', link: '/zh/panel/interfaces' },
      { text: '代理协议', link: '/zh/panel/proxies' },
      { text: '客户', link: '/zh/panel/clients' },
      { text: '分组', link: '/zh/panel/groups' },
      { text: '主机', link: '/zh/panel/hosts' },
      { text: '出站', link: '/zh/panel/outbounds' },
      { text: '路由', link: '/zh/panel/routing' },
      { text: '共享', link: '/zh/panel/sharing' },
      { text: '节点', link: '/zh/panel/nodes' },
      { text: '设置', link: '/zh/panel/settings' },
      { text: '代理商', link: '/zh/panel/operators' },
      { text: '引擎', link: '/zh/panel/engine' },
      { text: '订阅页面', link: '/zh/panel/subscription' },
      { text: 'Telegram 机器人', link: '/zh/panel/telegram' },
    ],
  },
  {
    text: '运维',
    items: [
      { text: '安全', link: '/zh/operations/security' },
      { text: '反向代理', link: '/zh/operations/reverse-proxy' },
      { text: '端口与防火墙', link: '/zh/operations/ports-firewall' },
      { text: '备份与恢复', link: '/zh/operations/backup-restore' },
    ],
  },
  {
    text: '示例',
    collapsed: true,
    items: [
      { text: '全部示例', link: '/zh/examples/' },
      { text: '域名证书', link: '/zh/examples/ssl-domain' },
      { text: 'IP 证书', link: '/zh/examples/ssl-ip' },
      { text: '通过 Cloudflare 申请通配符证书', link: '/zh/examples/wildcard-cloudflare' },
      { text: '全部流量走跳板', link: '/zh/examples/hop-all-traffic' },
      { text: 'Cloudflare WARP 出站', link: '/zh/examples/warp' },
      { text: '屏蔽广告和 BitTorrent', link: '/zh/examples/blocking-rules' },
      { text: '分流路由', link: '/zh/examples/split-routing' },
      { text: '备份到 Telegram', link: '/zh/examples/backup-telegram' },
      { text: '使用 cloud-init 安装', link: '/zh/examples/cloud-init' },
      { text: '迁移到另一台服务器', link: '/zh/examples/move-server' },
    ],
  },
  {
    text: '参考',
    items: [
      { text: 'w-ui 菜单', link: '/zh/reference/w-ui' },
      { text: 'wui 程序', link: '/zh/reference/wui' },
      { text: '配置', link: '/zh/reference/configuration' },
      { text: '数据库', link: '/zh/reference/database' },
      { text: 'API', link: '/zh/reference/api' },
      { text: '限制如何执行', link: '/zh/reference/how-it-works' },
      { text: '隐蔽传输', link: '/zh/reference/stealth' },
      { text: '错误信息', link: '/zh/reference/errors' },
    ],
  },
  {
    text: '帮助',
    items: [
      { text: '常见问题', link: '/zh/help/faq' },
      { text: '故障排除', link: '/zh/help/troubleshooting' },
      { text: '从其他面板迁移', link: '/zh/help/migration' },
      { text: '参与贡献', link: '/zh/help/contributing' },
      { text: '支持 W-UI ❤️', link: '/zh/help/donate' },
    ],
  },
  {
    text: '开发',
    collapsed: true,
    items: [
      { text: '架构', link: '/zh/development/architecture' },
      { text: '发布清单', link: '/zh/development/release-checklist' },
      { text: '弃用政策', link: '/zh/development/deprecation-policy' },
      { text: '保护 main 和发布', link: '/zh/development/branch-protection' },
    ],
  },
]

export const locale = {
  label: '简体中文',
  lang: 'zh-CN',
  link: '/zh/',
  themeConfig: {
    nav: [
      { text: '指南', link: '/zh/guide/install', activeMatch: '^/zh/guide/' },
      { text: '面板', link: '/zh/panel/overview', activeMatch: '^/zh/panel/' },
      { text: '示例', link: '/zh/examples/', activeMatch: '^/zh/examples/' },
      { text: '参考', link: '/zh/reference/w-ui', activeMatch: '^/zh/(reference|operations|help)/' },
    ],
    sidebar: { '/zh/': zhSidebar },
    outline: { level: [2, 3], label: '本页内容' },
    docFooter: { prev: '上一页', next: '下一页' },
    lastUpdated: { text: '最后更新' },
    returnToTopLabel: '返回顶部',
    sidebarMenuLabel: '菜单',
    darkModeSwitchLabel: '深色模式',
    langMenuLabel: '切换语言',
    notFound: {
      title: '页面未找到',
      quote: '这个地址下没有内容，页面可能已经移走。',
      linkText: '返回首页',
    },
  },
}

export const search = {
  translations: {
    button: { buttonText: '搜索', buttonAriaLabel: '搜索' },
    modal: {
      displayDetails: '显示详情',
      resetButtonTitle: '清除',
      backButtonTitle: '关闭',
      noResultsText: '没有找到相关结果',
      footer: { selectText: '选择', navigateText: '切换', closeText: '关闭' },
    },
  },
}
