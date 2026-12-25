---
description: "Çekirdeğin uyguladığı bir kotanın neden tek paket aşıldığı, yoklanan sayacın ise megabaytlarca aşıldığı, eşitleyicinin çekirdek durumunu veritabanına nasıl eşit tuttuğu ve her protokolü neyin çalıştırdığı."
---

# Sınırlar nasıl uygulanır {#how-enforcement-works}

Bu sayfa W-UI'nin müşterileri satın aldıklarında nasıl tuttuğunu açıklar: trafik sınırlarının neden kesin olduğu, panelin sunucunun durumunu her iki saniyede bir veritabanına nasıl eşit tuttuğu, her protokolü hangi programın çalıştırdığı ve sunucuyu başka yazılımlarla onları rahatsız etmeden nasıl paylaştığı.

## Sade sözlerle {#in-plain-words}

**Uygulama** (enforcement), bir kuralın gerçekten gerçekleşmesini sağlamaktır: 10 GB alan müşteri 10 GB alır, fazlasını değil ve planı biten müşteri bağlanamaz. **Çekirdek** (kernel), Linux işletim sisteminin özüdür; sunucunun gönderdiği veya aldığı her paket içinden geçer. **nftables** çekirdeğin güvenlik duvarıdır, her paketle ne yapılacağına karar veren kısmı. W-UI her müşterinin sınırını nftables'a yazar; böylece trafiği sınırda, tam pakette, panelin fark etmesini beklemeden çekirdeğin kendisi durdurur.

## Yoklayan panelden farkı {#the-difference-from-a-polling-panel}

Çoğu panel bir bayt sayacını birkaç saniyede bir yoklar ve sayı kotayı geçince müşteriyi devre dışı bırakır. İki yoklama arasında müşteri tam hızda aktarmaya devam eder. 100 Mbit hatta bu kabaca 25 MB aşımdır; gigabit hatta 250 MB. 1 GB'lık plan satıyorsanız hızlı müşteri sessizce 1,25 GB alır.

W-UI sınırı, müşterinin adresine bağlı bir `nftables` kota nesnesi olarak çekirdeğin kendisine yazar:

```
quota q_c14 { over 1073741824 bytes used 402653184 bytes }
```

Tavanı aşan paketi çekirdek düşürür. Panel veri yolunda değildir; bu yüzden aşım bir yoklama aralığı değil tek pakettir ve müşterinin 10 Mbit veya 10 Gbit hattı olması fark etmez.

Panel yine yoklar, ama yalnızca arayüz için kullanımı *okumak* ve bir cihazı tünelinden ne zaman çıkaracağına karar vermek için; bayt sınırını uygulamak için asla değil.

Her protokol aynı şekilde faturalanır. Hangisiyle bağlanırsa bağlansın her cihaz tünel içinde kendi adresiyle gelir ve çekirdek trafiğini o adresle sayar.

## Eşitleyici (reconciler) {#the-reconciler}

Doğruluk kaynağı veritabanıdır. Çekirdek durumu ondan türetilir ve olaylar geldikçe parça parça değiştirilmek yerine ona uyacak şekilde yeniden kurulur. İki saniyede bir:

1. **Topla:** nftables sayaçlarını atomik olarak oku ve sıfırla, sonra kullanımı tek bir sıralı yazıcıyla veritabanına yaz.
1. **Değerlendir:** kimin kotayı aştığına veya süresinin dolduğuna SQL ile karar ver.
1. **Uygula:** istenen cihaz kümesini ve istenen kural kümesini çekirdeğe ve tünellere it.

Böylece panel kendini onarır. Makine yeniden başlarsa, biri nftables'ı elle temizlerse veya panel yazarken öldürülürse sonraki tur her şeyi veritabanından yeniden kurar. Panel yeniden başlatması da kimseyi düşürmez: sürücüler zaten doğru olan bağlantı veya aygıtı asla silip yeniden oluşturmaz.

## Her protokolü ne çalıştırır {#what-runs-each-protocol}

| Protokol | Çalıştıran |
|----------|--------|
| WireGuard | Panelin sürdüğü, çekirdeğin kendi `wireguard` modülü. |
| AmneziaWG | `amneziawg` çekirdek modülü ya da bu çekirdekte modül derlenemediğinde kullanıcı alanı `amneziawg-go`. |
| OpenVPN | `openvpn`, arayüz başına bir süreç. |
| L2TP/IPsec | IPsec için strongSwan, L2TP için xl2tpd ve pppd. |
| IKEv2 | strongSwan, sunucudaki L2TP tünelinin kullandığı aynı örnek. |
| OpenConnect | ocserv. |
| PPTP | W-UI'nin kendi PPTP sunucusu (`wui pptpd`), her çağrı için pppd ile. |

Panel ayrıcalıksız bir kullanıcı olarak çalışır ve strongSwan, ocserv veya pppd başlatamaz. Son dört protokol için tüneli veri dizinindeki bir dosyada tarif eder; `wui-l2tp.service`'in çalıştırdığı bir root ajan (`wui l2tp-agent`) onu uygular. Systemd ajanı böyle bir tünel var olur olmaz başlatır ve hiçbiri kalmayınca kendiliğinden durur; tünelsiz sunucuda hiçbir şey çalışmaz ve port tutulmaz. Ajan panelin dizininden okuduğu her şeyi güvenilmez sayar ve bir dosyaya ulaşmadan tamamını denetler. Kimin bağlı olduğunu geri bildirir ve panelin istediği oturumları sonlandırır.

## Proxy girişleri {#proxy-inbounds}

Xray, Sing-box ve MASQUE farklı çalışır. Trafik kullanıcı alanındaki bir programda sonlanır; nftables onu müşteri başına sayamaz. Her motor her cihazın baytlarını sayar ve bir root ajan (`wui xray-agent`, `wui singbox-agent`, `wui masque-agent`) onları panelin okuyup müşteriye yazdığı bir rapor dosyasına yazar. Trafiği veya süresi biten müşteri sonraki turda girişten kaldırılır; aşım tek paket değil o ana kadar geçendir. Bkz. [Proxy protokolleri](/tr/panel/proxies#metering-and-limits).

## Tasarım notları {#design-notes}

- **Eşler (peer) farkla güncellenir, asla topluca değiştirilmez.** WireGuard eş başına oturum durumu tutar. Her turda listenin tamamını değiştirmek canlı el sıkışmaları yıkar; tünel iki uçtan bağlı görünürken hiç trafik taşımaz. Sürücü yalnızca değişeni gönderir.
- **Sınırlar yalnızca geçen trafiği değil panelin kendi makinesine gideni de kapsar.** Bu makinede sonlanan paketler forward kancasına hiç ulaşmaz. Girdi (input) kuralı olmadan burada çalışan bir çözümleyici müşteri verisini bedava taşırdı ve kesilmiş müşteri makinedeki her servise yine ulaşırdı.
- **Kota düşürmesi sayaçtan önce gelir.** Aksi halde düşürülen baytlar onu hiç almayan müşteriye faturalanırdı.
- **Hız sınırları filtreyle değil işaretle sınıflandırır.** Müşteri başına zaten var olan nftables zinciri pakete HTB sınıfını damgalar; böylece müşteri eklendikçe sınıflandırma maliyeti sabit kalır.
- **Çıkış politika yönlendirmesidir.** Her giden bağlantı işaretli bir yönlendirme tablosudur. Varsayılan giden bağlantının işareti eşleşmeyen her şeye (DNS dahil) konur ve o giden bağlantı kapalıyken müşteri trafiği sunucunun kendi adresinden sızmak yerine düşürülür.

## Çekirdekten ne gerekir {#what-needs-the-kernel}

Kesin sınırlar için `nft_quota`, hız sınırları için HTB (`sch_htb`) ve çekirdek WireGuard'ı için `wireguard`. AmneziaWG modülü derlenemediğinde kullanıcı alanı uygulamasına düşer. Betik her birini sınar ve ne bulduğunu söyler; Genel bakış sayfasındaki **Uygulama** satırı hangi modda olduğunuzu söyler.

## Sunucuyu başka projelerle paylaşma {#sharing-a-server-with-other-projects}

W-UI, üzerinde başka şeyler de çalışan bir makinede misafir olacak şekilde yazıldı: nginx arkasında bir web sitesi, Docker, başka bir VPN, bir veritabanı. Dokunduğu kendisinindir ve başka bir şey kaldırınca kendisininkini geri koyar.

| | W-UI'nin yaptığı | Dokunmadığı |
|---|---|---|
| **Güvenlik duvarı** | Yalnızca kendi nftables tabloları: `inet wui` (sınırlar), `inet wui_policy` (yönlendirme) ve `ip wui_nat` (tünellerin adres çevirisi). ufw veya firewalld açıkken tünellerin portlarını açar ve yalnızca açtığını kapatır. | Diğer her tablo ve zincir; kural kümesini asla temizlemez. Betik yalnızca zaten açık güvenlik duvarında port açar, hiç birini açmaz. |
| **Yönlendirme** | `0xa7xxxx` aralığında işaretler, 47000'den tablolar, 20000 ve üstü öncelikte kurallar. | İşareti *veya* tablosu aralığında olmayan her kural; böyle bir kural asla kaldırılmaz veya temizlenmez. |
| **Hız sınırları** | Kendi tünel aygıtlarında bir kuyruk. | Sunucunun ağ kartı ve kuyruğunu başka bir şeyin kurduğu her aygıt. |
| **Tünel aralıkları** | Yeni tünelin alt ağı makinede zaten olan bir ağla (Docker köprüsü, başka VPN veya sunucunun kendi ağı) çakışırsa reddedilir ve ret aygıtı adlandırır. | |
| **Portlar** | Panel ve abonelik servisi için rastgele boş port. Bir şeyin zaten kullandığı port tünele verilmez. | Diğer programların tuttuğu portlar, 80 dahil. 80'i alınmış bulan otomatik kurulum sormak yerine sertifikayı atlar. |
| **DNS** | Yalnızca tünellerin kendi ağ geçidi adreslerinde yanıtlar. | Diğer her adreste 53 portu, `systemd-resolved` dahil. |
| **Servisler** | strongSwan, xl2tpd, ocserv ve pppd kurulur ve kapalı bırakılır; ajan onları kendi dosyalarından çalıştırır. | Zaten çalıştırdığınız strongSwan, xl2tpd veya pptpd; portuna ihtiyaç duyan tünel nedeniyle reddedilir. |
| **PostgreSQL** | `wui` adlı bir rol ve veritabanı ve `pg_hba.conf`'un başında onlar için iki satır. | Diğer her veritabanı, rol ve satır; başka projelerin girişleri değişmez. |
| **Sertifikalar** | acme.sh'ta, Let's Encrypt'ten, her istekte adlandırılan kendi sertifikaları. | acme.sh'ın varsayılan otoritesi ve başka projelerin sertifikaları. Başarısız istek sonrası temizlik panelin kendisininkilerin ötesine ulaşamaz. |
| **Çekirdek** | `/etc/sysctl.d/99-wui.conf` içinde IPv4 ve IPv6 iletimi. | Diğer her ayar. |
| **Servis** | Kendi ayrıcalıksız kullanıcısı olarak, sistemin gerisi ona salt okunur, çalışır. | |

Tersi de geçerlidir. Sunucudaki başka bir şey panelin kurduğunu kaldırdığında, örneğin yapılandırması `flush ruleset` ile başlayan güvenlik duvarı yenilemesi (Debian'ın varsayılan `/etc/nftables.conf`'u böyledir; düz bir `systemctl restart nftables` yeter) veya yönlendirme kurallarını sıfırlayan başka bir VPN, panel iki saniye içinde fark edip kendisininkini geri koyar ve günlüğe `removed by something else on this server` yazar. Bu olmasaydı her sınır, her kapatılan müşteri ve tünellerden çıkan her rota hiçbir şey söylenmeden çalışmayı bırakırdı.
