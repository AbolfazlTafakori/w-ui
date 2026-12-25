---
description: "W-UI'nin protokole göre hangi portları kullandığı, panelin ve kurulum betiğinin sizin için neyi açtığı ve yalnızca onları açan hazır ufw, nftables ve bulut güvenlik duvarı kuralları."
---

# Portlar ve güvenlik duvarı {#ports-and-firewall}

Bu sayfa W-UI'nin ve tünellerinin kullandığı her portu listeler, panel ve kurulum betiğinin kendiliğinden neyi açtığını açıklar ve ufw, nftables ve bulut sağlayıcınızın güvenlik duvarı için hazır kurallar verir. Kural basittir: yalnızca kullandığınızı açın.

**Port**, sunucudaki numaralı kapıdır; her servis TCP veya UDP üzerinden kendi numarasında dinler. **Güvenlik duvarı** dışarıdakilerin hangi kapıları çalabileceğine karar verir. Bir tünelin portu kapalıysa müşterilerin uygulamaları hata mesajı olmadan zaman aşımına uğrar; bu yüzden "hiçbir şey bağlanmıyor" durumunda ilk bakılacak yer burasıdır.

## Portlar {#ports}

| Port | Protokol | Amaç |
|------|----------|---------|
| `22` | TCP | SSH. Açık tutun, yoksa kendinizi dışarıda bırakırsınız. |
| *panel portu* | TCP | Panel. Kurulumda rastgele; `w-ui settings` onu `port:` satırında yazdırır. |
| `80` | TCP | ACME (Let's Encrypt) doğrulaması, verilirken ve her yenilemede. |
| *abonelik portu* | TCP | Yalnızca abonelik servisinin kendi dinleyicisi varsa (`w-ui settings` içinde `subPort:`). |
| *arayüz başına* | UDP | Her WireGuard veya AmneziaWG arayüzünün dinleme portu. |
| `443` veya seçilen | TCP veya UDP | OpenVPN, arayüz başına. |
| `443` veya seçilen | TCP ve UDP | OpenConnect: TCP'de TLS, aynı numarada UDP'de DTLS. |
| `500`, `4500` | UDP | IKEv2 ve L2TP'nin altındaki IPsec. |
| `1701` | UDP | L2TP, IPsec içinde. |
| ESP (IP protokolü 50) | | NAT arkasında olmayan istemci için IPsec. NAT arkasında UDP 4500 içinde yol alır. |
| `1723` | TCP | PPTP'nin denetim bağlantısı. |
| GRE (IP protokolü 47) | | PPTP'nin verisi. Onsuz PPTP istemcisi bağlanır ve hiçbir şey taşımaz. |
| *veil portu* | UDP | WireGuard tünelinin veil taşıması. Panel açar. |
| *anchor / mirror portu* | TCP | WireGuard tünelinin anchor veya mirror taşıması (443 en çok web sunucusuna benzer). Panel açar. |
| web sunucunuzda `443` | TCP | drift, relay, mold ve bare ağ geçidine web sunucunuz veya CDN üzerinden ulaşır. Ön sunucu başka makinede değilse ağ geçidinin kendi portu 127.0.0.1'de dinler ve kapalı kalır. |
| `443` veya seçilen | TCP | Xray, AnyTLS veya ShadowTLS girişi. mKCP UDP kullanır. |
| `443` veya seçilen | UDP | Hysteria2, TUIC veya MASQUE girişi. |
| `10085`, `18639` | TCP | xray ve sing-box denetim portları, yalnızca 127.0.0.1'de. Bir şey açmayın. |
| *kendi portu* | protokole göre | Kendine port verilmiş L2TP, PPTP veya IKEv2 tüneli. Standart port da gerekmeye devam eder; bkz. [Arayüzler](/tr/panel/interfaces#ports-of-their-own-l2tp-pptp-and-ikev2). |

Sunucuda gerçekte ne dinlediğini görmek için:

```bash
ss -tulpn
```

## Sizin için açılanlar {#what-is-opened-for-you}

- **Panel.** ufw veya firewalld açıkken panel, GRE ve ESP dahil tünellerinin portlarını kendiliğinden geçirir: `wui-firewall.service` yeni tünelin gerektirdiğini açar, giden tünel için açtığını kapatır ve kuralınızı asla kapatmaz. [Proxy girişlerinin](/tr/panel/proxies) portlarına da aynı şekilde izin verilir. Her VPN tünelinin müşterilerine de izin verir: internete gönderdiklerine, ki ufw bunu varsayılan olarak düşürür, ve tünel adresindeki panel DNS'ine sorularına.
- **Kurulum betiği.** Zaten açık bir güvenlik duvarında panel portunu, abonelik portunu ve sertifika onun üzerinden yenileniyorsa 80 portunu açar. 127.0.0.1'e bağlı panel için port açılmaz.
- **Siz.** SSH'yi açık tutmak sizindir; bulut sağlayıcınızdaki her şey de.

## ufw, menüden {#ufw-from-the-menu}

`w-ui` → **23. Firewall**:

| Seçenek | Ne yapar |
|---|---|
| **1** Install Firewall | Eksikse ufw'yi kurar. Henüz etkin değilse SSH, HTTP, HTTPS, panel portu ve çalışan her WireGuard, AmneziaWG ve OpenVPN portuna izin verip etkinleştirir. |
| **2** Port List [numbered] | `ufw status numbered`. |
| **3** Open Ports | `80,443,2053` gibi bir liste veya `400-500` gibi bir aralık açar (aralık hem TCP hem UDP açar). |
| **4** Delete Ports from List | Kuralları kural numarasına veya porta göre siler. |
| **5** / **6** Enable / Disable Firewall | `ufw enable` / `ufw disable`. |
| **7** Firewall Status | `ufw status verbose`. |

## ufw, elle {#ufw-by-hand}

Çalıştırdığınız protokollerin satırlarını açın (`41234`'ü panel portunuzla, `51820`'yi her WireGuard portuyla değiştirin):

```bash
ufw allow 22/tcp
ufw allow 41234/tcp          # the panel port
ufw allow 80/tcp             # certificate renewal
ufw allow 51820/udp          # each WireGuard interface
ufw allow 443/tcp            # OpenVPN over TCP, or OpenConnect
ufw allow 443/udp            # OpenConnect's DTLS
ufw allow 500,4500/udp       # IKEv2 and L2TP/IPsec
ufw allow 1701/udp           # L2TP
ufw allow proto esp from any # IPsec without NAT
ufw allow 1723/tcp           # PPTP
ufw allow proto gre from any # PPTP's data
ufw route allow from 10.66.0.0/16             # each VPN tunnel's subnet: its internet
ufw allow from 10.66.0.0/16 to any port 53    # and its DNS
ufw --force enable
ufw status verbose
```

::: warning
Varsayılan-reddet politikasını açmadan önce SSH'ye izin verin ve kendinizi dışarıda bırakmamak için birincisini kapatmadan ikinci bir SSH oturumundan deneyin.
:::

## nftables {#nftables}

```nft [/etc/nftables.conf]
table inet filter {
  chain input {
    type filter hook input priority 0; policy drop;
    ct state established,related accept
    iif lo accept
    tcp dport { 22, 80, 443, 1723, 41234 } accept
    udp dport { 443, 500, 1701, 4500, 51820 } accept
    meta l4proto { esp, gre } accept
    icmp type echo-request accept
  }
}
```

Yükleyip denetleyin:

```bash
nft -c -f /etc/nftables.conf   # syntax check only
nft -f /etc/nftables.conf
systemctl enable nftables
```

Panel sizinkinin yanında kendi tablolarını (`inet wui`, `inet wui_policy`) tutar ve `filter`'a asla dokunmaz.

## Bulut güvenlik duvarları {#cloud-firewalls}

Hetzner, DigitalOcean, AWS ve diğerleri paket sunucuya ulaşmadan *önce* süzer. Aynı portları orada, sağlayıcının listelediği yerde GRE ve ESP'yi de açın. Betik bunu sizin için yapamaz ve söyler.

## Dışarıdan port kontrolü {#checking-a-port-from-outside}

Başka bir makineden:

```bash
nc -vz 203.0.113.9 41234      # TCP: "succeeded" means open
nc -vzu 203.0.113.9 51820     # UDP: no answer is normal; a "refused" means closed
```

UDP tünellerinde gerçek test, bir istemcinin bağlanıp panelde el sıkışma zamanının güncellenmesidir.

## İlgili {#related}

- [Güvenlik](/tr/operations/security)
- [Reverse proxy](/tr/operations/reverse-proxy)
