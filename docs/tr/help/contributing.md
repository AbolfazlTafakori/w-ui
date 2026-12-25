---
description: "W-UI'nin kaynaktan nasıl derleneceği, yerelde nasıl çalıştırılacağı, CI'ın çalıştırdığı testlerin nasıl yürütüleceği, nasıl çevrileceği ve değişikliğin nasıl gönderileceği."
---

# Katkıda bulunma {#contributing}

W-UI açık kaynaktır ve değişikliklere açıktır: kod, çeviri ve belgeler. Bu sayfa paneli kaynaktan derlemeyi, kendi makinenizde çalıştırmayı, CI'ın çalıştırdığı testleri yürütmeyi ve değişikliğinizi pull request olarak göndermeyi gösterir. Kodun nasıl düzenlendiği için önce [Mimari](/tr/development/architecture) sayfasını okuyun.

## Gerekenler {#what-you-need}

- Git.
- `go.mod` içinde adlandırılan sürümde Go (`go` ve `toolchain` satırları).
- Web arayüzü ve belgeler için Node.js 22 veya üstü.
- Tünelleri ve uygulamayı gerçekten çalıştırmak için Linux. Panelin kendisi her sistemde derlenir ve çalışır.

## Derleme {#build}

Web arayüzü ikili dosyaya gömülür, o yüzden önce onu derleyin:

```bash
git clone https://github.com/AbolfazlTafakori/w-ui
cd w-ui/web && npm ci && npx vite build && cd ..
CGO_ENABLED=0 go build -o wui ./cmd/wui
```

Web arayüzü olmadan derlenen ikili dosya `frontend placeholder embedded; run npm run build in web/ and rebuild` yazar.

Başka bir sistemden bir Linux sunucusu için derlemek:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o wui-linux-amd64 ./cmd/wui
```

arm64 sunucu için `GOARCH=arm64` kullanın. Bu şekilde yapılan derleme sürüm imzalama anahtarı taşımaz, bu yüzden **Update** düğmesi güncellemeyi reddeder; sunucuda `w-ui update` yine çalışır.

## Yerelde çalıştırma {#run-locally}

```bash
WUI_DATA_DIR=./data WUI_LISTEN=127.0.0.1:2096 ./wui
```

Boş veritabanıyla ilk başlatmada günlük `created first admin account; this password is shown once` yazar. Parolayı not edin.

nftables olmayan bir makinede panel, uygulamayı kullanılamaz olarak bildirip çalışır: her sayfa çalışır, sınırlar kaydedilir ama uygulanmaz.

Sıcak yeniden yüklemeli web arayüzü için `web/` içinde `npm run dev` çalıştırın. `/api` isteklerini `127.0.0.1:2096` üzerindeki ikiliye aktarır.

## Test {#test}

Değişikliği göndermeden önce CI'ın çalıştırdıklarını çalıştırın:

```bash
gofmt -l cmd internal tools        # must print nothing
go vet ./...
go test ./...
bash scripts/coverage-floor.sh
bash scripts/test-install-questions.sh install.sh
bash scripts/test-install-output.sh install.sh
cd web && npm run lint && npm test
```

CI ayrıca `staticcheck`, `govulncheck`, `go test -race -short`, PostgreSQL'e karşı testler, sekiz dağıtımda temiz kurulum, önceki sürümlerden yükseltmeler ve sürümler arası panel-düğüm uyumluluğunu çalıştırır. Listenin tamamı için [Sürüm kontrol listesi](/tr/development/release-checklist) sayfasına bakın.

Bazı testler golden dosyalarla karşılaştırır (API rota tablosu, model JSON'u, tam API yanıtları). Değişikliğinizin bunları değiştirmesi amaçlanıyorsa testi `-update` ile yeniden çalıştırıp farkı inceleyin; yalnızca başarısız bir testi geçirmek için golden dosyayı asla yeniden üretmeyin.

## Değişiklik gönderme {#send-a-change}

1. Depoyu fork'layıp bir dal oluşturun.
2. Pull request başına bir değişiklik yapın; yeni davranış için test ekleyin.
3. `main`'e karşı, neyin değiştiğini, nedenini ve nasıl sınadığınızı anlatan bir pull request açın.
4. Commit mesajını günlüğün üslubunda yazın: değişikliğin operatör için ne yaptığını anlatan bir cümle.
5. İncelemeden önce CI geçmelidir.

## Çeviri {#translate}

Panelin metni `internal/i18n/locales/` içindedir: `en.json` kaynaktır; `fa.json`, `ru.json`, `tr.json` ve `zh.json` çevirilerdir. Bir anahtarı her dosyada aynı yere ekleyin veya orada düzeltin.

## Belgeler {#documentation}

Bu site `docs/`'tur, VitePress ile derlenir: İngilizce kökte, Farsça `fa/` altında. Önizlemek için:

```bash
cd docs && npm ci && npm run dev
```

Her sayfa İngilizce, Farsça, Rusça, Türkçe ve Çince olarak bulunur ve `docs/.vitepress/config.mjs` içindeki kenar çubuğunda listelenir. Bir sayfa dillerden birinde eksikse veya kenar çubuğunda yoksa ve bir geliştirme sayfası var olmayan bir dosyayı anıyorsa bir Go testi başarısız olur. Değişikliği göndermeden önce `docs/` içinde `npm run build` çalıştırın.
