---
description: "Her müşterinin trafiğini başka bir sunucu üzerinden çıkarın; çıkış adresleri o sunucunun olsun, atlama kapalıyken sızdırmak yerine düşürülsün."
---

# Tüm trafik temiz bir sunucu üzerinden {#all-traffic-through-a-clean-server}

Bu rehber her müşterinin trafiğini ikinci bir sunucu üzerinden çıkarır; web siteleri bu sunucunun değil o sunucunun adresini görür. Müşteriler bu sunucuya ulaşabiliyor ama açık internete başka bir sunucudan (bir "atlama", hop) daha iyi ulaşılıyorsa olağan kurulumdur.

**Giden bağlantı** (outbound), müşteri trafiğinin bu sunucudan çıkış yoludur. `direct` (doğrudan bu sunucudan çıkış) her zaman vardır; burada uzaktaki sunucuya giden bir WireGuard giden bağlantısı ekleyip onu varsayılan yapacaksınız.

## Gerekenler {#what-you-need}

- WireGuard çalıştırabilen ikinci bir sunucu (**uzak sunucu**). En kolayı bir W-UI daha.
- Bu sunucunun uzak sunucunun WireGuard portuna UDP ile ulaşabilmesi.

## Adımlar {#steps}

1. **Uzak sunucuda bu sunucu için bir WireGuard eşi (peer) oluşturun.** Uzak sunucu W-UI ise: bir WireGuard arayüzü oluşturun, bir kullanıcılı bir müşteri ekleyin ve o kullanıcının `.conf` dosyasını indirin. Elinizde istemci `.conf` dosyası olduğu sürece başka herhangi bir WireGuard sunucusu da olur.

2. **Bu panelde giden bağlantıyı ekleyin.** **Giden bağlantılar**'a gidip eklemek için **+**'ya basın. **wireguard** protokolünü seçin, sonra **.conf yükle**'ye basıp dosyayı seçin. Özel anahtar, adres, eşin açık anahtarı ve **Uç nokta** doldurulur. `hop-de` gibi tanıyacağınız bir etiket verip **Kaydet**'e basın.

3. **Kontrol edin.** Yeni satırda, **Nasıl ölçülsün** altında **HTTP** seçiliyken **Denetle**'ye basın. Sonuç çıkış adresini ve ülkeyi gösterir: uzak sunucununkiler olmalıdır. Kontrol başarısızsa uzak sunucunun portuna buradan ulaşılamıyor demektir; bkz. [Başarısız olursa](#if-it-fails).

4. **Varsayılan yapın.** Satırın menüsünü açıp **En üste taşı**'yı seçin, sonra **Kaydet**. En üstteki giden bağlantı varsayılandır: artık her müşterinin trafiği buradan çıkar.

5. **Atlama kapalıyken ne olacağına karar verin.** **Yönlendirme → Temel yönlendirme → Varsayılan giden bağlantı çalışmazken trafiği engelle** varsayılan olarak açıktır: atlama çökerse müşteri trafiği bu sunucunun kendi adresinden gönderilmek yerine düşürülür. Yalnızca müşterilerin bu sunucuya geri düşmesini tercih ediyorsanız kapatın.

## Çalıştığını kontrol edin {#check-it-worked}

Herhangi bir tünele bağlı bir müşteri cihazından bir "IP adresim ne" sayfası açın. Uzak sunucunun adresini ve ülkesini göstermelidir. Bu panelde **Yönlendirme → Rota test aracı**'nda herhangi bir yabancı adres, atlama giden bağlantısını vermelidir.

## Başarısız olursa {#if-it-fails}

- **Kontrol başarısız veya zaman aşımı**: bu sunucudan `nc -vzu <far-ip> <port>` çalıştırın ve uzak sunucunun güvenlik duvarının WireGuard portuna (UDP) izin verdiğini doğrulayın.
- **Müşteriler 4. adımdan sonra interneti kaybediyor**: atlama kapalı ve kapalı-kalma (fail-closed) görevini yapıyor. Atlamayı düzeltin ya da `direct`'i tekrar en üste alın.

::: tip İpucu
Yerel trafiği bir kuralla dolambaçtan uzak tutun: bkz. [Yerel trafik doğrudan, gerisi atlama üzerinden](/tr/examples/split-routing).
:::
