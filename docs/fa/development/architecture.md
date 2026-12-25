---
description: "W-UI چطور ساخته شده: لایه‌ها از HTTP API تا کرنل، مالک هر بخش، و قاعده‌هایی که تست‌ها هر تغییر را با آن می‌سنجند."
---

# معماری {#architecture}

این صفحه برای توسعه‌دهندگان است. سازمان کد W-UI را توضیح می‌دهد: لایه‌ها از HTTP API تا کرنل لینوکس، اینکه کدام بسته مالک کدام قاعده است، و قاعده‌های معماری‌ای که مجموعهٔ تست روی هر تغییر اعمال می‌کند.

W-UI یک باینری Go است. همه‌چیز را در یک دیتابیس نگه می‌دارد و یک حلقه کرنل را با آن یکی می‌کند. این صفحه نقشه است: هر چیز کجاست و چه قاعده‌هایی آن را همان‌جا نگه می‌دارد. قاعده‌ها را `internal/archtest/arch_test.go` در هر `go test ./...` می‌سنجد، پس تغییری که یکی را بشکند در CI رد می‌شود، نه در بازبینی.

## لایه‌ها {#the-layers}

هر لایه فقط از لایه‌های پایین‌تر استفاده می‌کند.

```
 Entry points      api (HTTP)   tgbot   cmd/wui (CLI and the start)   web (Vue)
 ─────────────────────────────────────────────────────────────────────────────────
 Reporting         oversight: the security audit, the daily report, reminders
 ─────────────────────────────────────────────────────────────────────────────────
 Domain services   service: customers, tunnels, subscriptions, groups, the engine
                   operators: the owner, administrators and resellers, sign-in
                   fleet: the nodes as the panel keeps them, and what each is sent
                   egress: outbounds, providers, balancers, routing rules
                   nodes: probing and syncing the other servers
                   endpoints: the addresses customers' files point at (hosts)
                   panelconf: the panel's own settings
 ─────────────────────────────────────────────────────────────────────────────────
 Applying it       reconciler: the loop that makes the kernel match the database
                   backend + one driver per protocol, sharing agentkit
                   enforce (nftables), shaper (tc), routing (fwmark, hops)
 ─────────────────────────────────────────────────────────────────────────────────
 Data              database (+ model, numbered migrations), scope, ipam, backup
 ─────────────────────────────────────────────────────────────────────────────────
 Small pieces      fault, listfield, tunnelport, idset, optional, membership,
                   keyfile, wgkey, totp, certfile, each protocol's conf package,
                   devguide, handover (a node handing its own customers over)
```

**عامل root** (`l2tpagent`، سرویس `wui-l2tp`) جدا از پنل و با دسترسی root اجرا می‌شود، چون pppd و strongSwan و ocserv به root نیاز دارند؛ خود پنل هیچ‌وقت root نیست. این دو از راه فایل‌های پوشهٔ داده با هم حرف می‌زنند: پنل می‌نویسد هر تونل چه باشد و عامل هر ثانیه گزارش برمی‌گرداند. `agentkit` سمت پنلِ همین قرارداد است.

اینباندهای پراکسی عامل‌های root خودشان را با همین الگو دارند: `internal/xrayagent`، `internal/singboxagent` و `internal/masqueagent`. `internal/xraygen` و `internal/singboxgen` پیکربندی موتورها را می‌نویسند و `internal/xraylink`، `internal/sblink` و `internal/masquelink` آنچه مشتری وارد می‌کند.

## هر لایه چه کاری می‌کند {#what-each-layer-may-do}

- **درگاه می‌خواند، می‌پرسد چه کسی است و جواب می‌دهد.** handler درخواست را باز می‌کند، سرویس را صدا می‌زند و نتیجه را می‌نویسد. قاعده‌ای که در handler باشد را ربات، CLI و همگام‌سازی نود رعایت نمی‌کنند. `api` هیچ‌وقت مستقیم از دیتابیس نمی‌خواند؛ فقط `api.go` دیتابیس را می‌شناسد تا سرویس‌ها را بسازد.
- **سرویس دامنه مالک قاعده‌هایش است.** شروع مدت نماینده در اولین ورود مال `operators.Admins` است؛ خاموش کردن همهٔ تونل‌ها مال `service.DataPlane`. هر قاعده، یک جا.
- **خطای سرویس نوع دارد.** `fault.ErrInvalid`، `fault.ErrNotFound` و `fault.FieldError` (که نام فیلد فرم را دارد) همان‌هایی‌اند که API به 400، 404 و پیام زیر فیلد درست تبدیل می‌کند.
- **پرس‌وجوهای نماینده برای خودش محدود می‌شود.** `scope` مالک را به هر پرس‌وجو روی مشتری‌ها، دستگاه‌ها و گروه‌ها اضافه می‌کند. SQL خام روی این جدول‌ها رد می‌شود، مگر جایی که با `scope.Vouch` ضمانت شده و خودش بر اساس مالک محدود می‌کند.
- **دیتابیس فقط بزرگ‌تر می‌شود.** هر بار شروع، جدول‌ها از روی مدل‌ها ستون و index تازه می‌گیرند و چیزی که نسخهٔ قبلی ساخته حذف نمی‌شود (`additive_test.go`، روی دیتابیس هر نسخه از 1.0 به بعد). هر چیز بیشتر یک مهاجرت شماره‌دار در `database/migrate.go` است که یک بار اجرا و در `schema_migrations` ثبت می‌شود.
- **JSON یک تصمیم است.** مدل‌ها همان پاسخ API هستند، پس JSON هر مدل در `model/testdata/json-shape.golden` ثابت شده، مسیرها و اینکه چه کسی به هر کدام می‌رسد در `api/testdata/routes.golden`، و پاسخ‌های کامل در `cmd/wui/testdata/contract`. هر تغییری در این‌ها تا وقتی فایل golden با `-update` بازنویسی و diff بازبینی نشود رد می‌شود.

## قاعده‌هایی که تست‌ها اجرا می‌کنند {#the-rules-the-tests-enforce}

| قاعده | چرا |
|--|--|
| هیچ بسته‌ای متغیر صادرشده‌ای که تابع نگه دارد ندارد | hookی که از بیرون تنظیم شود رفتار بسته را تعیین می‌کند و آخرین تنظیم‌کننده برنده است. وابستگی به خود نمونه داده می‌شود. |
| فقط `cmd/wui` متغیر بستهٔ دیگری را می‌نویسد | یک تنظیم ساده (جای فایل‌ها) یک بار در شروع و پیش از هر خواندنی تنظیم می‌شود. |
| هیچ درایور تونلی درایور دیگری را import نمی‌کند | آنچه مشترک است در `backend/agentkit` است، تا تغییر یک پروتکل پروتکل دیگری را نشکند. |
| `api` از دیتابیس نمی‌خواند | بالا را ببینید: handlerها از سرویس می‌پرسند. |
| `egress`، `fault`، `listfield`، `tunnelport`، `backend`، `idset`، `optional`، `membership`، `endpoints`، `panelconf` و `handover` هیچ‌کدام از `service`، `operators` و `fleet` را import نمی‌کنند | دامنه‌ها روی این‌ها ساخته شده‌اند، نه برعکس. |
| `service`، `operators` و `fleet` همدیگر را import نمی‌کنند | این‌ها هم‌سطح‌اند. آنچه یکی از دیگری لازم دارد یا یک interface کوچک است که خودش تعریف می‌کند (`operators.Customers`، که `service.Clients` جوابش را می‌دهد)، یا در بسته‌ای زیر همه است (`membership`، که توابعش تراکنشِ صدازننده را می‌گیرند، تا مشتری‌های یک نماینده در همان تراکنشی تحویل داده شوند که نماینده را حذف می‌کند). |
| `service` و `egress`، `oversight` را import نمی‌کنند | آنچه از پنل گزارش می‌دهد آن را می‌خواند و هیچ‌وقت صدا زده نمی‌شود. |
| هیچ خطای دیتابیسی دور ریخته نمی‌شود (`TestNoDatabaseErrorIsIgnored`) | `_ = db.Find(&x).Error` وقتی دیتابیس مشغول است جوابی از هیچ می‌سازد. |

## آنچه هنوز یک بسته است، و چرا {#what-is-still-one-package-and-why}

`service` هنوز مشتری‌ها، تونل‌ها، اشتراک‌ها، گروه‌ها، صفحهٔ engine و سمت 3x-ui و Pasarguard است، حدود 16,000 خط بدون تست‌هایش. مشتری‌ها و تونل‌ها بعدی‌اند که جدا شوند، و با جابه‌جا کردن فایل جدا نمی‌شوند:

- سمت مشتری‌ها در یک جا خود سرویس تونل‌ها را به کار می‌گیرد (`Interfaces`، `CreateInterfaceInput`) و با خطاهای خود تونل‌ها (`ErrPoolExhausted`، `ErrDeviceLimit`) و پیش‌تنظیم AmneziaWG آن‌ها جواب می‌دهد.
- سمت تونل‌ها می‌خواند چه کسی آنلاین است (`onlineWithin`) و مصرف فایل‌های مشتری را.
- `xui.go` و `subscription.go` میان هر دو هستند: هر سمت بخشی از آن‌ها را به کار می‌برد.

جدا کردنشان یعنی یک interface کوچک از هر طرف و دو نیم شدن کد 3x-ui، روی مسیرهایی که پیکربندی مشتری از آن ساخته می‌شود. این تغییری است که باید جدا طراحی و سنجیده شود، در برابر ارتقای بایت‌به‌بایت یکسان از 2.6.4، نه اینکه با یک جابه‌جایی انجام شود.

## سیم‌کشی {#wiring}

تابع `run` در `cmd/wui/main.go` همان شروع است، به ترتیب، و هر مرحله تابعی در `start.go`. هر شیء ماندگار یک بار همان‌جا ساخته و به استفاده‌کننده‌هایش داده می‌شود: یک `service.Clients`، یک `service.Interfaces`، یک `egress.Tuning` (آنچه صفحهٔ engine تنظیم می‌کند)، و یک دسته بالانسر. تست‌ها نمونهٔ خودشان را می‌سازند و هر چه داده نشود (`SetLive`، `SetRemote`) به رفتار CLI برمی‌گردد.

## پایش در حال اجرا {#watching-it-run}

`GET /api/health` برای پایشگر دسترس‌پذیری `200` یا `503` می‌دهد؛ `GET /api/metrics` برای کسی که وارد شده متن Prometheus می‌دهد: هر تونل، آخرین اجرای حلقه، نوشتن‌های ناموفق مصرف، نودها و بکاپ‌ها.

## چیز تازه را کجا بگذاریم {#where-to-put-a-new-thing}

- **قاعدهٔ تازه دربارهٔ مشتری، تونل، اپراتور یا نود**: متدی روی سرویسی که مالک آن جدول است (`service`، `operators`، `fleet`)، با تست در همان بسته.
- **endpoint تازه**: یک ردیف در جدول `api/routes.go` (خودش مستند می‌شود)، handlerی که سرویس را صدا می‌زند، و `go test ./internal/api -run TestTheRouteTable -update`.
- **پروتکل تازه**: بستهٔ درایوری در `internal/backend` کنار `wgdriver` و بقیه که `backend.Backend` را پیاده می‌کند، ثبت‌شده در `cmd/wui`، و اگر عامل root اجرایش می‌کند با `agentkit`.
- **ستون تازه**: روی مدل، با برچسب JSON فقط اگر API باید نشانش دهد، بعد `go test ./internal/database/model -update` و نگاهی به diff.
- **تغییر دادهٔ قدیمی**: یک مهاجرت شماره‌دار تازه در انتهای فهرست، طوری نوشته شده که دو بار اجرا شدنش چیزی را عوض نکند.

## کف پوشش تست {#coverage-floors}

پوشش بسته‌هایی که ورود، جداسازی نماینده‌ها، بکاپ و صورت‌حساب را نگه می‌دارند در `scripts/coverage-floor.sh` کفی دارد؛ زیر آن CI رد می‌شود.

| بسته | کف | از چه محافظت می‌کند |
|---|---|---|
| `internal/radiusd` | 85% | اینکه ورود IKEv2 یا OpenConnect چه کسی را راه دهد |
| `internal/scope` | 80% | نماینده فقط مشتری‌های خودش را ببیند |
| `internal/keyfile` | 60% | کلید نشست و رمز بکاپ |
| `internal/backup` | 70% | آرشیوهای مهرشده و بازگردانی‌ها |
| `internal/database` | 50% | مهاجرت‌ها و dump قابل‌حمل |
| `internal/backend/agentkit` | 50% | سمت پنلِ عامل root |
| `internal/listfield` | 95% | فهرستی (تگ، دامنه، آدرس) که در یک فیلد ذخیره می‌شود |

بالا بردن کف بعد از افزودن تست خوش‌آمد است؛ پایین آوردنش تصمیمی برای بازبینی است.
