---
description: "همه‌ی پیام‌هایی که پنل، نصاب، اسکریپت به‌روزرسانی و منوی w-ui می‌توانند نشان دهند، معنی هر کدام و کاری که باید کرد."
---

# خطاها {#errors}

هر خطای W-UI جمله‌ای است که می‌گوید چه چیزی غلط است. این صفحه همه‌شان را، بر اساس جایی که می‌بینید، با معنی و کاری که باید کرد فهرست می‌کند. پیام‌ها دقیقاً نقل شده‌اند (پنل آن‌ها را به انگلیسی می‌گوید)؛ `…` جای مقداری است که عوض می‌شود (نام، عدد، مسیر).

## خطاها کجا دیده می‌شوند {#where-errors-appear}

| کجا | چطور |
|---|---|
| **پنل** | یک اعلان قرمز، یا برای فیلدی که تایپ کرده‌اید، پیام زیر همان ورودی. |
| **API** | JSON: `{"error": "…", "code": "…"}`؛ برای یک ورودی مشخص، `"field": "name"` هم. وضعیت `400` ورودی غلط، `401` وارد نشده، `403` رد شده، `404` نیست، `413` خیلی بزرگ، `429` قفل شده، `503` دیتابیس مشغول بود (دوباره امتحان کنید)، `500` ایراد خود پنل (جزئیات در لاگ است، هیچ‌وقت در جواب نه). |
| **لاگ پنل** | `journalctl -u wui`. `level=ERROR` یعنی چیزی شکست خورده؛ `level=WARN` یعنی چیزی که خوب است بدانید؛ هر دو `error=` با علت اصلی را دارند. |
| **نصاب** | `error: …` به رنگ قرمز، و نصب متوقف می‌شود. هر چه قبلش بوده انجام شده و هیچ چیز بعدش نه. |
| **`update.sh`** | همان؛ به‌روزرسانی ناموفق پنل قبلی را در حال اجرا می‌گذارد. |
| **منوی `w-ui`** | `[ERR] …` به رنگ قرمز. |

### کدهای خطا {#error-codes}

`code` کنار یک رد کردن ثابت است: یک اسکریپت می‌تواند با آن موردها را از هم جدا کند، در حالی که جمله ممکن است عوض شود.

| کد | معنی |
|---|---|
| `invalid` | ورودی اشتباه است؛ جمله (و `field` اگر باشد) می‌گوید کدام. |
| `notFound` | چیزی که نام برده شده وجود ندارد، یا از آنِ کسی نیست که درخواست داده. |
| `capacity.insufficient` | برای این تغییر کاربر کافی باقی نمانده. |
| `tokens.none` / `tokens.insufficient` | توکن API ندارید، یا توکنی برای صادر کردن نمانده. |
| `tokens.resellerCannotIssue` | توکن‌های نماینده را ادمینِ او صادر می‌کند. |
| `operator.paused` | اپراتور، یا کسی بالاتر از او، متوقف است. |
| `client.deviceLimit` | سقف دستگاه خارج از محدوده است. |
| `interface.addressesExhausted` | تونل آدرس خالی ندارد. |
| `database.busy` | تغییر دیگری دیتابیس را نگه داشته بود؛ هیچ چیز عوض نشد. چند ثانیه بعد دوباره امتحان کنید. |
| `internal` | تقصیر خود پنل؛ با شماره‌ی مرجعی که در جمله آمده در لاگ ثبت شده. |

خطایی که می‌گوید **internal error** باگ یا سرور خراب است، نه ورودی غلط: با `journalctl -u wui -n 50` خطی را که با `request failed` شروع می‌شود بخوانید و همراه آن خط گزارشش کنید.

### کدهای مشکل {#problem-codes}

بعضی ایرادها جواب یک درخواست نیستند، بلکه حالتی از سرورند. **نمای کلی** نشانشان می‌دهد و `GET /api/problems` فهرستشان می‌کند، هر کدام با کدی ثابت:

| کد | معنی | چه کنید |
|---|---|---|
| `loop.failed` | آخرین دور حلقهٔ اعمال محدودیت‌ها شکست خورد. | `journalctl -u wui -n 50`؛ [موتور اعمال محدودیت](#the-enforcement-engine) را ببینید. |
| `enforce.failed` | جدول فایروال نوشته نشد. | بررسی کنید `nft` کار می‌کند و ماژول‌های کرنل بارگذاری شده‌اند. |
| `usage.notWritten` | مصرف در دیتابیس نوشته نشد. | فضای دیسک؛ در PostgreSQL، اینکه سرور بالاست. |
| `limit.disconnectFailed` | دستگاهی که به خاطر اتصال‌های زیاد کنار گذاشته شده بود قطع نشد. | جزئیات می‌گوید کدام تونل؛ آن را دوباره راه بیندازید. |
| `node.unreachable` | یک نود جواب نداد. | بررسی کنید نود روشن است و از این سرور در دسترس. |
| `node.limitPartial` | نشست‌های یک نود شمرده نشدند، پس محدودیت اتصال بدون آن حساب شد. | مثل بالا؛ وقتی نود جواب دهد برطرف می‌شود. |
| `tunnel.down` | تونلی که روشن است در حال اجرا نیست. | تونل را **راه‌اندازی مجدد** کنید؛ خطایش می‌گوید چرا متوقف شده. |

## ورود و نشست‌ها {#signing-in-and-sessions}

| پیام | معنی | چه کنید |
|---|---|---|
| `incorrect username or password` | یکی از دو تا اشتباه است. عمداً برای هر دو یک جواب داده می‌شود تا نام کاربری به‌تنهایی قابل حدس نباشد. | هر دو را چک کنید. ریست: `w-ui` ← 7، یا `wui admin reset --username NAME`. |
| `that code is not right` / `that code is not right. Check your phone's clock is correct and try the next one.` | کد دومرحله‌ای نخواند. هر کد ۳۰ ثانیه اعتبار دارد؛ گوشی‌ای که ساعتش عقب/جلو است کدهایی می‌سازد که سرور رد می‌کند. | منتظر کد بعدی بمانید. ساعت گوشی را روی خودکار بگذارید. اگر اپ احراز هویت را از دست داده‌اید: `w-ui` ← 7 و به «حذف دومرحله‌ای» **y** بگویید. |
| `that password or code is not right` | روشن/خاموش کردن دومرحله‌ای رمز فعلی (و اگر روشن است، کد) را می‌خواهد. | دوباره وارد کنید. |
| `too many attempts from this address; try again in … ` (429) | بعد از چند تلاش ناموفق، ورود برای آن آدرس و آن حساب محدود می‌شود. | زمان گفته‌شده صبر کنید. اگر خودتان نبودید، `w-ui` ← 22 نشان می‌دهد چه کسی در می‌زند. |
| `your session has ended; sign in again` | توکنی فرستاده نشده، یا کوکیِ توکن نیست؛ توکنی که از یک مرورگر به مرورگر دیگر کپی شود به‌تنهایی کار نمی‌کند. | در همین مرورگر دوباره وارد شوید. |
| `this needs a signed-in administrator, not an API token` (403) | یک توکن API، که مال ماشین است، کاری را خواسته که فقط مدیر می‌تواند: حساب و دو‌مرحله‌ای خودِ مدیر، صدور توکن، بکاپ، ثبت نود، تنظیمات پنل، ری‌استارت. | با ورود به پنل انجامش بدهید. توکن برای اتوماسیون و برای پنلی است که این را به‌عنوان نود استفاده می‌کند. |
| `too many requests` (429, subscription link) | این آدرس لینک‌های سابسکریپشنِ زیادی را خواسته که وجود ندارند: یک اسکن. لینک‌های واقعی همچنان سرو می‌شوند؛ فقط حدس زدن کند می‌شود. | به اندازهٔ `Retry-After` صبر کنید. |
| `session expired, sign in again` | عمر توکن تمام شده (تنظیمات ← عمومی ← بیشینه زمان جلسه وب) یا توکنی نیست که این پنل صادر کرده باشد. | دوباره وارد شوید. |
| `you were signed out everywhere; sign in again` | از وقتی این توکن صادر شده، رمز عوض شده یا **خروج از همه‌جا** زده شده. | دوباره وارد شوید. |
| `that access token is not valid` | توکن API `wui_…` که باطل شده یا هرگز وجود نداشته. | از صفحهٔ API یکی بسازید، یا `wui token issue --name NAME`. |
| `not signed in` | `/api/auth/me` بدون سشن صدا زده شده. | وارد شوید. |
| `the current password is incorrect` (403) | تغییر رمز، رمز قبلی را می‌خواهد. | دوباره وارد کنید؛ فراموش شده: `w-ui` ← 7. |
| `the new password must be at least 8 characters` | رمز تازه خیلی کوتاه است. | رمز بلندتری انتخاب کنید. |
| `a username of at least 3 characters` / `that username is too long` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | همان قواعد ساخت ادمین، بدون حساسیت به حروف بزرگ و کوچک. | نام دیگری. |
| `give a new username, a new password, or both` | فرم تغییر خالی ارسال شده. | چیزی که باید عوض شود را پر کنید. |

## درخواست‌هایی که پنل نمی‌تواند بخواند {#requests-the-panel-cannot-read}

| پیام | معنی | چه کنید |
|---|---|---|
| `the request body could not be read as JSON` | بدنهٔ درخواست JSON معتبر نیست. | از اسکریپت: کوتیشن‌ها را چک کنید؛ `Content-Type: application/json` بفرستید. از پنل: صفحه را رفرش کنید؛ نسخه‌ها ناهماهنگ‌اند. |
| `the request had no body` | یک POST/PUT بدون بدنه رسیده. | سند را بفرستید. |
| `that request is too large` (413) | بدنه‌ها تا ۱ مگابایت‌اند؛ آپلودها (بکاپ، پروفایل) سقف بزرگ‌تر خودشان را دارند. | برای بکاپ از endpoint آپلود استفاده کنید؛ برای بقیه، درخواست غلط است. |
| `this request carried a field this server does not know: …. The panel and its interface are probably different versions` | JSON کلیدی دارد که سرور نمی‌شناسد. | بعد از به‌روزرسانی پنل را رفرش کنید؛ از اسکریپت، آن فیلد را حذف کنید. |
| `unsupported language "…"; available: …` | `/api/i18n/xx` برای زبانی که همراه پنل نیست. | `en`، `fa`، `ru`، `tr` یا `zh` را به کار ببرید. |
| `that is not a range this panel keeps. Ask for 5m, 1h, 6h, 24h, 48h or 7d` | تاریخچه برای بازه‌ای درخواست شده که نگه داشته نمی‌شود. | یکی از همان‌ها. |
| `action must be enable, disable or delete` | عمل گروهی با فعل ناشناخته. | یکی از سه تا. |
| `no file was sent` / `that file could not be read: it did not arrive whole, or was not sent as a file` | آپلودی بدون بخش فایل، یا فایلی که سر راه نیمه‌کاره مانده. | فایل را پیوست کنید و دوباره بفرستید. |
| `that file is larger than %d MB, the largest backup this panel accepts` (413) | آپلودی بزرگ‌تر از بزرگ‌ترین آرشیوی که پنل می‌خواند. | فایل به این بزرگی بکاپ W-UI نیست؛ مطمئن شوید فایل درست است. |
| `this panel runs without permission to replace its own binary, and the update helper is not installed on this server. …` (412) | پنل بدون دسترسی root اجرا می‌شود و این سرور هنوز `wui-update.path` ندارد؛ هر سروری که قبل از ۲.۳.۲ نصب شده. | دستوری را که پیام می‌دهد یک‌بار با root اجرا کنید: `bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)`. |
| `this build carries no release-signing key, so it will not install an update` / `the downloaded panel is not signed by this project` / `that release has no signature beside its build` / `that release has no build for …` / `could not reach the release list: …` / `this project has published no releases yet` / `the release list answered …` / `already on the newest release` | به‌روزرسانی از داخل پنل. هیچ چیزی تغییر نکرده. | بعداً دوباره امتحان کنید، یا با `update.sh` به‌روز کنید. |
| `the update helper did not answer. Check it on the server: systemctl status wui-update.path wui-update.service` / `could not ask the helper: …` / `the new panel did not start: …` | برنامهٔ کمکی شکست خورده؛ پنل قبلی همچنان اجراست. | دستوری را که نشان داده می‌شود اجرا کنید. |
| `the update helper did not answer. Check it on the server: …` | نسخه برای سرویس کمکی گذاشته شد و ظرف دو دقیقه جوابی نیامد. | `systemctl status wui-update.path wui-update.service`؛ `journalctl -u wui-update -n 30`. |
| `… is not newer than the installed …; nothing was installed` | سرویس کمکی نسخهٔ قدیمی‌تر را، حتی امضاشده، نصب نمی‌کند. | کاری لازم نیست؛ پنل نسخه‌اش را نگه می‌دارد. |
| `an update is already being installed` (409) | *نصب* زده شده در حالی که یک نصب در جریان است؛ در تب دیگر، یا قبل از بارگذاری دوباره. | صبر کنید: پنجره همان نصب را نشان می‌دهد و وقتی تمام شد صفحه بارگذاری می‌شود. |
| `the download stopped at … of … bytes` | اتصال به GitHub قبل از رسیدن کامل نسخه قطع شد. چیزی نصب نشد. | *دوباره* را بزنید؛ روی سروری که مسیرش به GitHub ناپایدار است، ساعت خلوت‌تری امتحان کنید. |
| `the panel's database was busy writing another change and did not free up in time, so nothing was changed. Try again in a few seconds` | تغییر بزرگ دیگری دیتابیس را نگه داشته بود (503، کد `database.busy`). | چند ثانیه صبر کنید و تکرار کنید. |

## مشتری‌ها (کلاینت‌ها) {#customers-clients}

| پیام | معنی | چه کنید |
|---|---|---|
| `name is required` | نام خالی است. | به مشتری نامی بدهید. |
| `at most … characters` / `no line breaks or control characters` | نام مشتری یا دستگاه، یا یادداشت، از ستونش بلندتر است (نام ۱۲۸، دستگاه ۶۴، یادداشت ۵۱۲) یا شکستِ خط دارد. | کوتاه‌ترش کنید و در یک خط بنویسید. |
| `choose at least one server for this customer` | هیچ اینترفیسی تیک نخورده. | تونل‌(های) مجاز مشتری را تیک بزنید. |
| `Not found: …` | آی‌دی اینترفیسی که وجود ندارد؛ معمولاً صفحهٔ کهنه بعد از حذف. | رفرش کنید؛ تونل موجود را انتخاب کنید. |
| `one of those interfaces does not exist` / `choose at least one interface` | همان، در ساخت گروهی. | دست‌کم یک اینترفیس را تیک بزنید؛ اگر یکی حذف شده صفحه را دوباره بارگذاری کنید. |
| `device limit must be between 0 and 50` | اتصال هم‌زمان. | عددی در همان بازه. |
| `… devices requested; at most … per customer` | فایل‌های دستگاه حداکثر 64 است. | برای این مشتری دستگاه کمتری بخواهید. |
| `expiry is in the past` | تاریخ انقضا گذشته است. | تاریخ آینده بدهید، یا خالی بگذارید تا منقضی نشود. |
| `unknown reset cycle "…"` | چرخهٔ ریست ترافیک را پنل نمی‌شناسد. | `none`، `daily`، `weekly` یا `monthly`. |
| `the duration cannot be negative` | روزهای شروع-با-اولین-اتصال زیر صفر. | صفر یا بیشتر. |
| `this customer already has a device called "…"` | نام دستگاه برای هر مشتری یکتاست. | نام دیگری. |
| `there is no group called "…"` | قانون یا عمل گروهی گروهی را نام برده که نیست. | اول گروه را بسازید، یا نام را درست کنید. |
| `a group called "…" already exists` / `a group needs a name` / `that name is too long` | نام گروه تکراری، خالی یا زیادی بلند است. | نام دیگری انتخاب کنید؛ حداکثر 64 نویسه. |
| `a tag prefix can only contain letters, digits, - and _` / `a tag cannot contain a comma or a space` | پیشوند ساخت گروهی یا یک تگ نویسهٔ غیرمجاز دارد. | حرف، رقم، `-` و `_` به کار ببرید. |
| `a username and password only apply when the customer is on an OpenVPN or L2TP tunnel` | برای مشتری‌ای که تونل OpenVPN یا L2TP ندارد نام کاربری/رمز وارد شده. | یک تونل OpenVPN یا L2TP تیک بزنید، یا فیلدها را خالی بگذارید. |
| `an OpenVPN username is 3 to 48 characters` / `an OpenVPN username can only contain letters, digits, - _ . and @ (found "…")` | نام کاربری قواعد را رعایت نکرده. | چیزی مثل `roya` یا `roya.k`. |
| `two users were given the same username "…"; each logs in as themselves` | دو ردیف تب Credentials یک نام کاربری دارند. | برای هر کاربر یکی متفاوت. |
| `the username "…" is already used on …` | نام کاربری روی هر تونل OpenVPN یکتاست. | نام دیگری. |
| `an OpenVPN password is 6 to 64 characters` / `an OpenVPN password cannot contain spaces` | رمز قواعد را رعایت نکرده. |  |
| `a subscription id is 8 to 64 characters` / `a subscription id can only contain letters, digits, - and _ (found "…")` | شناسهٔ اشتراکی که در تب Credentials تایپ شده. | چیزی مثل `roya-2024-link`، یا خالی بگذارید تا ساخته شود. |
| `that subscription id cannot be used; choose another, or leave it empty for one to be drawn` | هر لینک در کل پنل یکتاست؛ اینکه مال کیست گفته نمی‌شود. | شناسهٔ دیگر، یا خالی. |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | پنج شناسهٔ تکراری در یک ساعت از یک نماینده: راهی برای فهمیدن اینکه کدام لینک‌ها وجود دارند. | خالی بگذارید. |
| `device limit reached` (400) | مشتری همین حالا ۶۴ فایل دستگاه دارد، بیشترین ممکن. | دستگاهی را حذف کنید. |
| `address pool exhausted` (400) | زیرشبکهٔ تونل آدرس آزاد ندارد. | زیرشبکهٔ بزرگ‌تر روی اینترفیس، یا اینترفیس دیگر. |
| `no interfaces configured; create one before adding customers` (log) | مشتری قبل از هر تونلی ساخته شده. | اول یک اینترفیس بسازید. |
| `every address on … is in use. Give it a wider subnet, or remove devices that are no longer needed` | برای دستگاه تازه آدرسی نمانده. | همان کاری که پیام می‌گوید. |
| `this customer already has … devices (…), which is the most one can hold` | سقف دستگاه برای یک مشتری. | یک دستگاه را حذف کنید. |
| `customers cannot be added to a … inbound (…) of a 3x-ui panel` / `the inbound … was removed on its 3x-ui panel` | آن اینباندِ نود مشتری نمی‌پذیرد. | تونل دیگری انتخاب کنید. |
| `no clients selected` / `… clients selected, limit is 1000` / `nothing to change` / `unknown action …` | عمل گروهی بدون انتخاب، با تعداد زیاد، یا بی‌هیچ تغییر. | حداکثر 1000 مورد را انتخاب کنید و تغییری برگزینید. |
| `refusing to bulk delete … clients` | آن دسته از مشتری‌ها را نمی‌شود یک‌باره حذف کرد. | آن‌ها را انتخاب کنید و حذف کنید. |
| `how many is between 1 and 200` / `a name prefix is required for this naming` / `the prefix and postfix together are at most 48 characters` | ساخت گروهی. | فیلدی را که نام برده شده اصلاح کنید. |
| `created … of … before failing: …` | ساخت گروهی وسط کار متوقف شد. مشتری‌هایی که ساخته شده‌اند می‌مانند. | علت بعد از دونقطه را بخوانید؛ بقیه را بسازید. |
| `an L2TP password is printable characters with no spaces, quotes, # or backslash` | رمز فایل secrets سرور را خراب می‌کند. | آن نویسه‌ها را بردارید. |
| `no customer called …` | ربات یا یک درخواست مشتری‌ای را نام برده که وجود ندارد. | نام را بررسی کنید. |
| `no devices to configure` / `no configuration could be produced for …: its interfaces are not running` | مشتری دستگاهی ندارد، یا هیچ تونلش در حال اجرا نیست. | دستگاهی اضافه کنید، یا تونل را راه بیندازید. |
| `no key of kind …` | از API خواسته شده نوع کلیدی بسازد که وجود ندارد. | نوعی را به کار ببرید که درخواست پیشنهاد می‌کند. |
| `the traffic allowance can be at most 1 PiB` / `the duration can be at most … days` / `that is more than a hundred years` / `that is more than a pebibyte` / `kind is time or traffic` | اضافه کردن زمان یا حجم با مقدار ناممکن. | مقدار کوچک‌تر. |
| `days must not be zero` / `no group named` / `the new name cannot be empty` / `group names are limited to 64 characters` / `that name is not available` / `which group?` | عمل روی گروه. | مقدار را اصلاح کنید. |
| `the file contains no clients` / `unknown conflict policy …` | وارد کردن (import). | فایلی که مشتری دارد، و سیاستی که فرم پیشنهاد می‌کند. |
| `one of those files does not belong to this customer` / `this customer has no files to rotate` / `this customer holds no … file to rotate` / `a protocol is …, …, …, …, … or …` | ساخت کلید تازه برای فایل‌های انتخابی. | فایل‌های همین مشتری را انتخاب کنید. |
| `this customer has no user …` | درخواست کاربری از پلن را نام برده که آن پلن ندارد. | مشتری را دوباره بارگذاری کنید. |
| `each sale of yours is held to … days, so a customer needs an end date` / `each sale of yours is held to … days; this gives …` / `each sale of yours is held to … of traffic, so a customer needs a traffic limit` / `each sale of yours is held to … of traffic; this gives …` | مالک یا ادمین شما طولانی‌ترین و بزرگ‌ترین فروش را تعیین کرده. | داخل آن بمانید، یا بخواهید بالا برده شود. |
| `no users left` / `new credentials hand this plan on, and cost …; you have … left` | کاربرهای شما تمام شده‌اند. | بیشتر بخواهید. |

### دادن مشتری‌ها به اپراتور دیگر {#handing-customers-to-another-operator}

| پیام | معنی | چه کنید |
|---|---|---|
| `no customers selected` | چیزی تیک نخورده. | اول مشتری‌ها را تیک بزنید. |
| `only the owner and an admin hand customers to another operator` / `an admin hands customers to themselves or their own resellers` / `customers go to an admin or a reseller` | اینکه چه کسی می‌تواند مشتری بدهد، و به چه کسی. | اپراتوری مجاز انتخاب کنید. |
| `no operator …` / `… of the customers selected` | آن اپراتور یا بعضی از مشتری‌ها دیگر نیستند، یا مال شما نیستند. | دوباره بارگذاری و انتخاب کنید. |
| `the operator receiving them has no servers to sell; give them one first` | گیرنده نمی‌توانست به آن‌ها سرویس دهد. | به او سروری بدهید. |

## نمایندگان و اپراتورها {#resellers-and-operators}

آنچه به نماینده گفته می‌شود، و آنچه مالک در صفحهٔ «نمایندگان» می‌بیند.

### حساب خود نماینده {#a-reseller-s-own-account}

| پیام | معنی | چه کنید |
|---|---|---|
| `your account has been switched off` | هنگام ورود: مالک این حساب را غیرفعال کرده. همه‌ی کاربرانش هم قطع‌اند. | از مالک بخواهید دوباره فعالش کند. |
| `your account has been switched off` / `your account's term has ended` / `your data allowance is used up` | روی هر تغییری؛ کاربر جدید، ویرایش، صفر کردن، دستگاه جدید. حساب متوقف است، پس کاربرانش قطع‌اند و تا تمدید چیزی درباره‌شان تغییر نمی‌کند. دیدنشان کار می‌کند. | از مالک بخواهید فعالش کند، تاریخ را تمدید کند، یا حجم را از نو شروع کند. |
| `that server is not one of yours` | سروری که انتخاب شده جزو سرورهایی نیست که مالک به این نماینده داده، یا پس گرفته شده. کاربرانی که از قبل رویش هستند کار می‌کنند و هنوز می‌شود ویرایششان کرد یا از آن برداشت. | سروری از فهرستِ نمایش‌داده‌شده انتخاب کنید. |
| `this needs … at once and … of your … are free; remove or let a customer end, or ask for more` | کاربرهای شما به‌صورت «ظرفیت باز» (هم‌زمان) شمرده می‌شوند و برای این مشتری، برگرداندنش یا کاربرهای اضافه‌اش جای خالی نمانده. مشتری چهارکاربره چهار جا می‌گیرد. | یک مشتری را حذف کنید، بگذارید یکی تمام شود، تعداد کاربر یک مشتری را کم کنید، یا کاربر بیشتر بخواهید. |
| `this needs … and you have … left; ask for more to be added` | کاربرهای شما به‌صورت «ظرفیت مصرفی» شمرده می‌شوند: ساختن، تمدید و افزایش کاربر هر کدام واحد مصرف می‌کنند و هیچ واحدی برنمی‌گردد. | از ادمین یا مالک بخواهید کاربر بیشتری اضافه کند. |
| `your customers are counted in users, so each is for a number of users: give 1 or more` | برای یک مشتری «بدون محدودیت دستگاه» گذاشته شده؛ سقف کاربر این را نمی‌تواند بشمارد. | برای مشتری یک تعداد کاربر مشخص بگذارید. |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | پنج شناسهٔ سابسکریپشنِ تکراری ظرف یک ساعت انتخاب شده. | شناسه را خالی بگذارید؛ برای مشتری ساخته می‌شود. |
| `this part of the panel is the owner's` | صفحه یا درخواستی که فقط مالک می‌تواند استفاده کند. روی نودِ v2.0.0 تا v2.6.0، هر درخواست پنل مدیرش هم، که در نتیجه نود را در دسترس‌نبودن نشان می‌دهد. | روی چنین نودی: یک‌بار `w-ui update` روی سرور نود. |

### صفحهٔ نمایندگان {#the-resellers-page}

| پیام | معنی | چه کنید |
|---|---|---|
| `only the panel's owner manages operators` | فقط مالک می‌تواند نماینده اضافه، ویرایش یا حذف کند. | با حساب مالک وارد شوید. |
| `a username of at least 3 characters` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | نام کاربری با قواعد نمی‌خواند، یا اپراتور دیگری آن را دارد؛ با هر ترکیبی از حروف بزرگ و کوچک. | نام دیگری بزنید؛ دکمه‌ی ساخت خودکار نامی می‌سازد که می‌خواند. |
| `a password of at least 8 characters` | رمز کوتاه است. | دکمهٔ ساخت رمز را بزنید. |
| `a term of 1 to … days` | برای *شروع از اولین ورود* تعداد روزی خارج از محدوده داده شده. | عددی بین ۱ تا ۳۶۵۰ بزنید، یا این گزینه را خاموش کنید و تاریخ انتخاب کنید. |
| `another reseller's customers are already filed under "…"` | دو نماینده زیر یک گروه در لیست کاربران از هم جدا نمی‌شوند. | نام گروه دیگری بزنید. |
| `"…" is one of this reseller's own groups` | گروه همراه گروه مالک از نماینده پنهان می‌شد و گروه خودش از صفحه‌اش ناپدید می‌شد. | نام دیگری بزنید. |
| `a reseller's customers have to be filed under something` | گروه پاک شده. | یک نام گروه وارد کنید. |
| `one of those servers no longer exists` | وقتی پنجره باز بوده سروری حذف شده. | پنجره را دوباره باز کنید. |
| `one of those servers is on a machine reserved for another operator` | نودی که این سرور رویش است برای نماینده‌ی دیگری رزرو شده. | سروری روی نود دیگر انتخاب کنید، یا مالک نود را عوض کنید. |
| `the panel has one owner and it cannot be handed over from here` / `the owner's role cannot be changed` / `the owner cannot be switched off` / `the panel's owner cannot be deleted` | مالک تنها حسابی است که نمی‌شود سطحش را پایین آورد، متوقفش کرد یا حذفش کرد. | — |
| `change your own account from the security settings, not from here` / `you cannot delete the account you are signed in with` | ردیف خود مالک از این صفحه ویرایش نمی‌شود. | تنظیمات ← امنیت. |
| `… has … customers: say whether to keep them under your own account or delete them with the operator` | حذف نماینده‌ای که کاربر دارد نیاز به تصمیم درباره‌ی آن کاربران دارد. | *بمانند، زیر حساب من* یا *آن‌ها هم حذف شوند* را انتخاب کنید. |
| `only the owner grants pages` / `only the owner and admins manage resellers` / `this page is not one of yours` / `could not check your pages` | اپراتوری صفحه یا عملی را به کار برده که به او داده نشده. | از مالک آن صفحه را بخواهید. |
| `you have no API tokens: an admin is given them by the owner, a reseller is issued one by their admin` / `a reseller's API tokens are issued by their admin: ask your admin for one` / `you have no tokens left to issue; ask the owner for more` | توکن‌ها از بالا به پایین داده می‌شوند. | از بالادستی خود بخواهید. |
| `this needs you signed in, not an API token` | این عمل فقط برای کسی است که وارد شده. | آن را در پنل انجام دهید. |
| `give the token a name of up to 64 characters, so you know what it is for` / `a token lasts up to 365 days, or 0 for no end` / `tokens are given as a number from 0 to …` / `token capacity is an admin's; a reseller's tokens are issued by their admin` | فرم توکن. | مقدار را اصلاح کنید. |
| `users are given as a number from 0 to …` / `a reseller under an admin with a user ceiling is given a number of users` / `that is … more users than you have free (…)` / `only users the reseller has not used can be taken back: …` | دادن کاربر به دیگران. | عددی داخل آنچه دارید. |
| `that server is not one of yours to hand down` / `that is more traffic than you have left to hand down` | ادمین به نماینده بیشتر از مال خودش داده. | فقط آنچه در اختیار دارید بدهید. |
| `only an admin can be let see every customer or every server` / `only the owner lets an admin see past their own customers and servers` / `an admin may create resellers only` / `an admin cannot change a reseller's role` / `only the owner sets how many tokens an admin has` / `… is not a role this panel has` / `… is not a page that can be granted` | اجازه‌ای که فقط مالک دارد، یا مقداری ناشناخته. | از مالک بخواهید. |
| `the longest sale is 0 (no rule) to … days` / `the most traffic one sale gives is at most a petabyte` / `your own sales are held to … days, so your reseller's are too: 1 to …` / `your own sales are held to a traffic limit, so your reseller's are too, no larger than yours` / `a new link or password costs you users, so it costs your reseller too` | قواعد فروش نماینده نمی‌تواند از مال شما بازتر باشد. | آن‌ها را داخل قواعد خودتان بگذارید. |

### جابه‌جا کردن نماینده {#moving-a-reseller}

مالک نماینده را، با همهٔ مشتری‌هایش، زیر ادمین دیگری می‌برد. [نمایندگان](/fa/panel/operators) را ببینید. `POST /api/admins/{id}/move` با `dryRun` می‌گوید چه اتفاقی می‌افتاد.

| پیام | معنی | چه کنید |
|---|---|---|
| `only the panel's owner moves a reseller to another admin` | یک ادمین یا نماینده امتحان کرده. | با حساب مالک وارد شوید. |
| `only a reseller is moved under an admin` / `no operator …` | حساب جابه‌جاشده نماینده نیست، یا دیگر وجود ندارد. | یک نماینده انتخاب کنید. |
| `the reseller is already there` | مقصد همان جایی است که الان است. | دیگری را انتخاب کنید. |
| `that admin no longer exists` / `a reseller goes under an admin, or back to you` | مقصد دیگر نیست، یا ادمین نیست. | یک ادمین، یا مستقیم زیر خودتان. |
| `that admin is paused, and every customer of … would go off with them` | جابه‌جایی زیر ادمینِ متوقف همه را قطع می‌کرد. | اول ادمین را فعال کنید. |
| `counting the past usage would use up the traffic of … and pause them` | **Count past traffic** حجم ادمین را تمام می‌کرد. | خاموشش بگذارید، یا حجم را بالا ببرید. |
| `that admin has a user ceiling and … has none; give the reseller a number of users first` | ادمین کاربر می‌شمارد و نماینده عددی ندارد. | به نماینده کاربر بدهید، بعد جابه‌جا کنید. |
| `that admin has … users free, and … was given …` | ادمین تازه کاربر آزاد کافی ندارد. | به ادمین بیشتر بدهید، یا عدد نماینده را کم کنید. |
| `the reseller was moved by someone else just now; try again` | دو جابه‌جایی هم‌زمان. | دوباره بارگذاری و امتحان کنید. |

### زمان و حجم برای چند نفر با هم {#time-and-traffic-for-many-at-once}

| پیام | معنی | چه کنید |
|---|---|---|
| `select the customers first` | چیزی انتخاب نشده؛ بدون انتخاب هیچ چیزی تغییر نمی‌کند. | کاربران را تیک بزنید، یا تیک بالای جدول و بعد *انتخاب همه*. |
| `enter an amount of time` / `enter an amount of traffic` | همهٔ فیلدها خالی یا صفر بودند. | ماه، روز یا ساعت، یا TB، GB یا MB، را وارد کنید. |
| `… is a number of zero or more; choose add or take back for the direction` | مقدار منفی یا غیرعددی. | مقدار را همان‌طور وارد کنید و برای کم کردن *کم کردن* را انتخاب کنید. |
| `… customers selected; at most … at once` / `more than … customers match; narrow the filter` | انتخاب بزرگ‌تر از چیزی است که یک درخواست می‌پذیرد. | با گروه، وضعیت یا جست‌وجو محدودترش کنید. |

### چند نماینده با هم {#many-resellers-at-once}

| پیام | معنی | چه کنید |
|---|---|---|
| `no resellers selected` / `… resellers selected; at most … at once` | انتخاب خالی است، یا بزرگ‌تر از آنچه یک درخواست می‌پذیرد. | دوباره انتخاب کنید؛ انتخاب خیلی بزرگ را چند بخش کنید. |
| `the panel's owner is not changed from a selection` / `your own account cannot be part of a selection; change it from the security settings` | ردیف مالک هیچ‌وقت دسته‌جمعی تغییر نمی‌کند. | از تنظیمات ← امنیت تغییرش بدهید. |
| `a panel administrator has no ceiling to change` | تمدید، تعیین سقف یا سرور فقط برای نماینده‌هاست. | مدیرهای پنل را از انتخاب بیرون بگذارید. |
| `give the traffic allowance, or 0 for no limit` / `give the customer limit, or 0 for no limit` / `choose at least one server` | مقداری که این کار لازم دارد داده نشده. | در پنجره پرش کنید. |
| `say whether to keep their customers under your own account or delete them too` | حذف دسته‌جمعی نماینده‌ها همان تصمیمِ حذف یک نماینده را لازم دارد. | *بمانند، زیر حساب من* یا *آن‌ها هم حذف شوند* را انتخاب کنید. |

## اینترفیس‌ها (تونل‌ها) {#interfaces-tunnels}

| پیام | معنی | چه کنید |
|---|---|---|
| `the endpoint host can only contain letters, digits, . and - (found "…")` / `the endpoint host is too long` / `an IPv6 endpoint goes in brackets, as in [2001:db8::1]` | چیزی که روی خط Endpoint فایل هر مشتری می‌رود: نام دامنه یا آدرس، نه چیز دیگر. | `vpn.example.com`، `203.0.113.5` یا `[2001:db8::1]`. |
| `DNS "…" is not an IP address; give one or more, separated by commas` | فیلد DNS آدرس resolver می‌گیرد. | `1.1.1.1` یا `1.1.1.1, 8.8.8.8`. |
| `a device name is at most 15 characters` / `a device name can only contain letters, digits, . - and _ (found "…")` | اینترفیس NAT نام دستگاه کرنل است. | `eth0`، `ens3`. |
| `a tunnel needs a name` / `name is required` | نام خالی است. | به تونل نامی بدهید. |
| `a tunnel called "…" already exists on …` / `a tunnel called "…" already exists on this server` | نام‌ها در هر سرور یکتا هستند. | نام دیگری. |
| `a tunnel name is at most 15 characters; "…" is …` / `a tunnel name can only contain letters, digits, - and _ (found "…"); it names a network device, not a host` | نام، نام دستگاه کرنل می‌شود (`wg0`)؛ دامنه این‌جا موقع بالا آمدن شکست می‌خورد. | چیزی مثل `wg0` یا `ir443`؛ دامنه در **اندپوینت** می‌رود. |
| `… overlaps …, the subnet of tunnel "…"; every tunnel on a server needs its own range` | دو تونل روی یک رنج به کرنل دو مسیر برای یک آدرس می‌دهد. | رنج متفاوت، مثل `10.67.0.0/16`. |
| `… overlaps … on …, a network already on this server — another program's, such as Docker or another VPN, or the server's own; pick a range nothing here uses` | این رنج از قبل روی یکی از دستگاه‌های شبکهٔ خودِ ماشین است؛ bridge داکر، اینترفیس یک VPN دیگر، شبکهٔ خودِ سرور. تونل روی آن ترافیک آن‌ها را به داخل تونل می‌برد. | رنجی که هیچ چیز روی سرور از آن استفاده نمی‌کند؛ `ip -brief address` نشان می‌دهد چه چیزهایی هست. |
| `"…" is too small for the … devices on this tunnel` | زیرشبکهٔ جدید دستگاه‌های موجود را جا نمی‌دهد. | رنج بزرگ‌تر. |
| `unknown protocol "…"` | به API پروتکلی داده شده که پنل سرویس نمی‌دهد، یا نود ندارد. | `wireguard` یا `openvpn`. |
| `no driver available for "…" on this server` | کرنل یا باینری آن پروتکل این‌جا نیست (`wg`/`awg`/`openvpn`). | نصبش کنید: نصب‌کننده را دوباره اجرا کنید. |
| `listen port … is out of range` | پورت بیرون از بازه است. | 1–65535. |
| `port … is already in use on this server (…).` `Something else is listening there — another VPN, or another program.` `Choose a different port` | پورت UDP/TCP قابل bind نبود. | پورت دیگری، یا آنچه پورت را گرفته متوقف کنید (`ss -lunp`). |
| `the panel is not allowed to bind port … (…). ` | زیر ۱۰۲۴ بدون capability. | یونیت نصب‌کننده `CAP_NET_BIND_SERVICE` می‌دهد؛ یونیت دستی هم باید بدهد. |
| `subnet "…": …` | CIDR نیست، یا خیلی کوچک است. | مثل `10.9.0.0/24`. |
| `endpoint host is required` / `endpoint host is required; it is what clients dial` | آدرسی که مشتری‌ها به آن وصل می‌شوند. | نام یا آدرس عمومی سرور. |
| `"…" needs a port, as in vpn.example.com:51820` / `"…" has no host part` / `"…" is not an address the panel can read` | اندپوینت یا میزبان بدشکل. | نام میزبان یا آدرس بنویسید؛ پورت را فقط جایی که فیلد می‌خواهد اضافه کنید. |
| `MTU … is out of range (576-9000)` | اندازهٔ بسته بیرون از چیزی است که تونل اجازه می‌دهد. | عددی در بازه بنویسید؛ [اینترفیس‌ها](/fa/panel/interfaces#sizing-the-mtu) را ببینید. |
| `AmneziaWG mode applies to WireGuard only` / `unknown mode "…"` | AmneziaWG برای پروتکل دیگری خواسته شده، یا حالت ناشناخته است. | `standard` را به کار ببرید، یا برای AmneziaWG وایرگارد. |
| `a tunnel called … already exists on …` | نام‌ها در یک سرور یکتایند. | نام دیگری. |
| `endpoint host is required; it is what clients dial` | **اندپوینت** خالی است. | نام میزبان یا IP. |
| `port … is already in use on this server (…). Something else is listening there — another VPN, or another program. Choose a different port` | چیز دیگری پورت را گرفته. | پورت دیگر، یا آن را متوقف کنید (`ss -ltnup`). |
| `the panel is not allowed to bind port … (…). Ports below 1024 need CAP_NET_BIND_SERVICE` | یونیت دست‌ساز این توانایی (capability) را ندارد. | اضافه‌اش کنید، یا پورتی بالای 1024 بردارید. |
| `… … is already the … port of the tunnel … on this server` / `… … is already the port of the tunnel … on this server` / `… … is held by IPsec, L2TP or PPTP themselves; choose another port, or … for the standard one` | تونل دیگری آن را گرفته. | پورت دیگر. |
| `OpenConnect's DTLS needs UDP … too, or turn DTLS off` / `L2TP needs UDP 1701 and nothing else can hold it` / `PPTP needs TCP 1723 and nothing else can hold it` | پروتکل آن پورت را هم لازم دارد. | آزادش کنید، یا همان کاری که پیام می‌گوید. |
| `transport must be udp or tcp, not …` / `only OpenVPN and WireGuard have a choice of transport` | فیلد پروتکل انتقال. | `udp` یا `tcp`، یا اصلاً نفرستید. |
| `advanced WireGuard options apply to WireGuard tunnels only` / `obfuscation settings apply to AmneziaWG tunnels only` / `a pre-shared key applies to L2TP tunnels only` / `L2TP without IPsec applies to L2TP tunnels only` / `these settings apply to OpenConnect tunnels only` / `ways of signing in apply to IKEv2 tunnels only` | تنظیمِ پروتکل دیگری فرستاده شده. | آن را از درخواست بردارید. |
| `the pre-shared key is … to … printable characters, with no spaces, quotes, # or backslash` | کلید L2TP. | اصلاحش کنید. |
| `an OpenConnect MTU is … to …; … leaves room for DTLS on most links` / `an … MTU is … to …; … leaves room for its headers` / `with S4 = … an MTU of … makes every data packet too big for the link; at most …, or lower S4 first` | MTU. | مقداری در بازه. |
| `… already has an … tunnel; a server carries one, because the clients use fixed ports` | L2TP، PPTP و IKEv2 هر کدام یکی در هر سرورند. | همان موجود را به کار ببرید. |
| `… runs …; … needs W-UI 3.0 or later on the node. Update it first` / `… runs …; identifier ranges and I1-I5 need W-UI 3.0 or later on the node. Update it first` | نود قدیمی است. | نود را به‌روز کنید. |
| `… is switched off; turn it on before putting a tunnel on it` | نود خاموش است. | روشنش کنید. |
| `unknown traffic reset cycle …` | چرخهٔ ریست تونل در API. | `none`، `hourly`، `daily`، `weekly` یا `monthly`. |
| `a command may not contain a null byte` / `the hook is … characters; keep it under 4000` | PostUp یا PostDown وایرگارد. | کوتاه یا پاکش کنید. |
| `an L2TP subnet is IPv4 with room for at least two devices` | ساب‌نت خیلی کوچک است. | /30 یا بزرگ‌تر. |
| `an inbound of a 3x-ui or Pasarguard node; change it on that panel` / `an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | متعلق به پنل دیگر است. | همان‌جا انجامش دهید. |
| `choose the tunnel to move them to` / `there is no tunnel … to move them to` / `the tunnel … is on the server being removed; choose a tunnel on another` / `the tunnel … is an inbound of another panel; choose one of this panel's tunnels` / `customer(s) are on … and no other server: move them to another tunnel, or remove them` | حذف تونل یا نودی که مشتری دارد. | تونل دیگری انتخاب کنید، یا مشتری‌ها را حذف کنید. |
| `no free internal subnet for the inbound` | برای اینباند پراکسی بازهٔ آدرسی نمانده. | تونل‌های بی‌استفاده را حذف کنید. |
| `this panel's own server cannot be removed` | سرور محلی دائمی است. | — |
| `… belongs to another panel and cannot be copied here` | کپی کردن اینباند یک نود. | روی همان پنل بسازید. |
| `… needs AmneziaWG, and this kernel has no …` | حالت مبهم‌سازی ماژول `amneziawg` یا `amneziawg-go` می‌خواهد. | نصب‌کننده را دوباره اجرا کنید (هر دو را نصب می‌کند)؛ یا وایرگارد ساده. |
| `… already exists and belongs to another WireGuard …` / `… already exists and is not a tunnel this panel …` | اینترفیس کرنلی با این نام هست و مال ما نیست. | نام دیگر، یا اینترفیس سرگردان را حذف کنید (`ip link del`). |
| `… did not come up within …` / `interface did not start` (log) | درایور نتوانست لینک را بالا بیاورد. | `error=` خط لاگ: معمولاً پورت، ماژول یا مجوز. |
| `… still carries … interface(s); remove the server with its tunnels and customers, which does it in one step` | حذف نودی که هنوز تونل دارد. | روی نود **حذف سرور** را بزنید، که مشتری‌ها و تونل‌هایش را در یک مرحله جابه‌جا یا حذف می‌کند (`POST /api/nodes/{id}/remove`). |
| `… device(s) still use "…"; remove it with its customers, which moves or removes them in the same step` | حذف اینترفیسی که مشتری دارد. | **حذف اینترفیس** را بزنید، که سرورهای دیگرِ مشتری‌ها را نگه می‌دارد و آنهایی را که فقط روی همین تونل‌اند جابه‌جا یا حذف می‌کند (`POST /api/interfaces/{id}/remove`). |
| `an L2TP subnet is IPv4 with room for at least two devices (a /30 or larger)` | بازه IPv6 است یا خیلی کوچک. | بازهٔ IPv4 با /30 یا بزرگ‌تر، مثل `10.77.0.0/16`. |
| `udp … is this tunnel's … port` | پورت دومِ انتخاب‌شده برای این تونل همان است که تونل از قبل به کار می‌برد. | پورت دیگری انتخاب کنید. |
| `… is an inbound of a 3x-ui or Pasarguard node; change it on that panel, and it is read here within a minute` / `… is an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | اینباند متعلق به پنل دیگر است. | همان‌جا تغییرش دهید یا حذفش کنید. |
| `a WireGuard profile is per device, because it carries that device's own key` | از API یک فایل وایرگارد برای کل تونل خواسته شده. | فایل یک دستگاه را بخواهید. |
| `… customer(s) are on … and no other server: move them to a tunnel on another, or remove them` | سروری که حذف می‌شود تنها سرور این مشتری‌هاست. | انتخاب کنید کجا بروند، یا همراه آن حذفشان کنید. |

### ترنسپورت‌های پنهان {#stealth-transports}

| پیام | معنی | چه کنید |
|---|---|---|
| `a WireGuard tunnel's transport is udp, veil, anchor, drift, relay, mold, bare or mirror, not …` | ترنسپورت ناشناخته است. | یکی از همین‌ها. |
| `plain UDP is on the tunnel's own port and takes no other` / `a port of its own is needed for …, beside the tunnel's` / `port … is the tunnel's own; … needs one beside it` | پورت ترنسپورت. | پورت دومی بدهید؛ برای `udp` هیچ. |
| `only a standard WireGuard tunnel takes …; AmneziaWG's packets are its own` / `only a WireGuard tunnel's stealth transport takes a port of its own` | پروتکل آن را نمی‌پذیرد. | وایرگارد استاندارد به کار ببرید. |
| `… is not an address or a range` | یک ردیف فهرست پراکسی. | IP یا CIDR. |

## پروتکل‌های پراکسی {#proxy-protocols}

پنل مقدار را همراه با فیلدی که به آن تعلق دارد رد می‌کند. [پروتکل‌های پراکسی](/fa/panel/proxies) را ببینید.

### هر اینباند پراکسی {#any-proxy-inbound}

| پیام | معنی | چه کنید |
|---|---|---|
| `native xray settings apply to an xray tunnel only` / `Hysteria2 settings apply to a Hysteria2 tunnel only` / `TUIC settings apply to a TUIC tunnel only` / `AnyTLS settings apply to an AnyTLS tunnel only` / `ShadowTLS settings apply to a ShadowTLS tunnel only` / `MASQUE settings apply to a MASQUE tunnel only` | API بلوک یک پروتکل را به دیگری فرستاده. | فقط مال خودش را بفرستید. |
| `only a native xray inbound carries xray settings` / `only a Hysteria2 inbound carries Hysteria2 settings` / `only a TUIC inbound carries TUIC settings` / `only an AnyTLS inbound carries AnyTLS settings` / `only a ShadowTLS inbound carries ShadowTLS settings` / `only a MASQUE inbound carries MASQUE settings` | همان، هنگام ویرایش. | فقط مال خودش را بفرستید. |

### اینباندهای Xray {#xray-inbounds}

پیام‌های فرم یا API با `xray:` شروع می‌شوند.

| پیام | معنی | چه کنید |
|---|---|---|
| `xray: unknown variant …` / `xray: unknown transport …` / `xray: unknown security …` / `xray: unknown flow …` / `xray: unknown fingerprint …` / `xray: unknown alpn …` / `xray: unknown tls version …` / `xray: unknown mkcp header …` / `xray: unknown xhttp mode …` / `xray: unknown routing mode …` | مقداری که API پیشنهاد نمی‌دهد. | یکی از مقدارهای فرم. |
| `xray: reality is for vless or trojan, not …` / `xray: reality cannot wrap the … transport` | Reality به VLESS یا Trojan روی TCP، gRPC یا XHTTP نیاز دارد. | نوع یا ترنسپورت را عوض کنید، یا TLS به کار ببرید. |
| `xray: reality needs a dest to borrow a handshake from` / `xray: reality needs at least one server name` / `xray: reality xver is 0, 1 or 2, not …` | **سایت Reality** خالی است، یا نسخهٔ PROXY غلط است. | سایتی بنویسید. |
| `xray: reality needs its key pair` / `xray: reality post-quantum needs its ml-dsa-65 pair` / `xray: shadowsocks needs its server key` / `xray: VLESS Encryption needs its key pair` / `xray: ECH needs its key pair` | کلیدی که پنل می‌سازد نیست. | گزینه را خاموش و دوباره روشن کنید، یا اینباند را از نو بسازید. |
| `xray: VLESS Encryption is for vless, not …` / `xray: ECH is a TLS feature, not for …` / `xray: ECH needs a public (cover) name` | یک گزینه جور درنمی‌آید. | نوع یا امنیت را عوض کنید؛ نام را بدهید. |
| `xray: a fallback is for vless or trojan, not …` / `xray: a fallback needs the tcp transport` / `xray: unknown fallback alpn …` / `xray: fallback xver is 0, 1 or 2, not …` | **فال‌بک‌ها**. | VLESS یا Trojan روی TCP. |
| `xray: shadowsocks needs one of its AES 2022 ciphers, not …` / `xray: shadowsocks takes no transport security` / `xray: shadowsocks is served over tcp` / `xray: unknown shadowsocks network …` | تنظیمات Shadowsocks. | رمزنگاری AES 2022، بدون امنیت، TCP. |
| `xray: a flow is for vless over tls or reality, not …/…` | flow جور درنمی‌آید. | flow را به پنل بسپارید. |
| `xray: tls needs a certificate, or the panel's own` | TLS بدون گواهی. | گواهی را بچسبانید یا مسیرهایش را بدهید. |
| `the panel has no certificate in date for "…". Issue one for that name, set the server name to the one it has, or turn the panel's certificate off and give the inbound its own` / `the panel has no certificate in date for a TLS xray inbound; issue one, or give the inbound its own` (log) | **استفاده از گواهی پنل** روشن است و پنل برای آن نام گواهی ندارد. | از منوی `w-ui` یکی بگیرید، **نام سرور (SNI)** را درست کنید، یا گواهی را بچسبانید. |
| `only an inbound on the panel's own server takes the panel's certificate: its key would have to go to the node with it. Give this one a certificate of its own` | اینباند روی یک نود است. | گواهی پنل را خاموش کنید و گواهی خودش را بدهید. |
| `xray: listen address … is not an IP` | **آدرس**. | یک IP، یا خالی. |
| `xray: unknown share address strategy …` / `xray: a custom share address needs an address` / `xray: a share address is a host only, no scheme, port or path` / `xray: subscription sort order cannot be negative` | فیلدهای **اشتراک**. | همان کاری که پیام می‌گوید. |
| `xray: raw settings: …` / `xray: raw streamSettings: …` / `xray: raw sniffing: …` / `xray: xhttp extra: …` / `not a JSON object: …` | یک کادر خام شیء JSON نیست. | JSON را درست کنید، یا خالی‌اش کنید. |
| `xray: unknown sockopt tproxy …` / `xray: unknown sockopt tcpcongestion …` / `xray: unknown sockopt domainStrategy …` / `xray: unknown sniffing target …` | مقدارهای سوکت یا sniffing. | یکی از مقدارهای فرم. |
| `xray: unknown allocate strategy …` / `xray: allocate refresh cannot be negative` / `xray: allocate concurrency cannot be negative` | **تخصیص پورت**. | مقدار را اصلاح کنید. |
| `xray: external proxy …: …` / `a front needs a destination to dial` / `port … is out of range` / `unknown forceTls …` / `unknown fingerprint …` / `unknown alpn …` | یک ردیف **پراکسی‌های بیرونی**؛ عدد آن را مشخص می‌کند. | ردیف را اصلاح کنید. |
| `xray: unknown geo mode …` / `xray: geo source must be an http or https URL` | **داده‌های جغرافیایی**. | اصلاحش کنید. |
| `xray: unknown routing domainStrategy …` / `xray: unknown dns queryStrategy …` / `xray: an outbound has no tag` / `xray: outbound tag … is reserved` / `xray: duplicate outbound tag …` / `xray: outbound … has unknown protocol …` / `xray: outbound … settings: …` / `xray: outbound … streamSettings: …` / `xray: routing rule … has no outbound` / `xray: routing rule … names unknown outbound …` / `xray: routing rule … has unknown network …` / `xray: routing rule … names unknown protocol …` | مسیریابی مخصوص اینباند. | قاعده یا خروجیِ نام‌برده را اصلاح کنید. |

### Hysteria2، TUIC، AnyTLS، ShadowTLS و MASQUE {#hysteria2-tuic-anytls-shadowtls-and-masque}

پیام با نام پروتکل شروع می‌شود، مثل `hysteria2: …`.

| پیام | معنی | چه کنید |
|---|---|---|
| `tls: unknown certificate mode …` / `tls: unknown min version …` / `tls: unknown max version …` / `tls: the file mode needs a certificate and a key path` / `tls: the inline mode needs a certificate and a key` | بلوک TLS. | هر دو را پر کنید، یا خودامضا را برگزینید. |
| `hysteria2: unknown obfs type …` / `hysteria2: obfs packet size cannot be negative` / `hysteria2: obfs min packet size cannot exceed max` / `hysteria2: obfs packet size is only for the gecko obfuscator` | مبهم‌سازی. | مقدار را اصلاح کنید. |
| `hysteria2: unknown masquerade type …` / `hysteria2: the proxy masquerade needs a URL` / `hysteria2: the file masquerade needs a directory` | استتار (masquerade). | آنچه لازم دارد را پر کنید. |
| `hysteria2: unknown bbr profile …` / `hysteria2: bandwidth cannot be negative` / `hysteria2: ignore-client-bandwidth and the up/down caps cannot both be set` | پهنای باند. | یکی از دو را تنظیم کنید. |
| `tuic: unknown congestion control …` / `tuic: unknown udp relay mode …` / `tuic: heartbeat cannot be negative` / `tuic: auth timeout cannot be negative` | تنظیم ظریف TUIC. | مقدار را اصلاح کنید. |
| `shadowtls: unknown inner shadowsocks method …` / `shadowtls: handshake port out of range` / `shadowtls: unknown wildcard sni mode …` / `shadowtls: a per-SNI handshake needs a server name` / `shadowtls: per-SNI handshake port out of range for …` | ShadowTLS. | مقدار را اصلاح کنید. |

### موتورها و عامل‌ها {#engines-and-agents}

پنل این‌ها را روی تونل نشان می‌دهد و در لاگش می‌نویسد؛ خطوط خود عامل‌ها در `journalctl` مربوط به [یونیت‌هایشان](/fa/panel/proxies#on-the-server) است.

| پیام | معنی | چه کنید |
|---|---|---|
| `the xray engine service is not answering` / `the sing-box engine service is not answering` / `the MASQUE engine service is not answering` / `its report is stale` | عامل اجرا نمی‌شود یا دیگر گزارش نمی‌دهد. `yet; it is starting` یعنی صبر کنید. | یونیت و لاگ عامل را بررسی کنید. |
| `installing xray` / `installing the sing-box engine` / `installing the MASQUE engine` | اولین راه‌اندازی. | صبر کنید. |
| `xray is not installed; put the xray binary on this server` / `sing-box is not installed; put the sing-box binary on this server` | برنامه نصب نیست. | نصاب را بدون `--no-proxy-cores` اجرا کنید. |
| `xray refused the config: …` / `sing-box refused the config: …` | موتور تنظیمات این اینباند را نمی‌خواند. کنار گذاشته می‌شود و بقیه کار می‌کنند. | متن بعد از دونقطه تنظیم را نام می‌برد؛ معمولاً جایگزین خام است. |
| `… port … cannot be taken: …` | برنامهٔ دیگری پورت اینباند را گرفته. فقط همین اینباند از کار افتاده. | آن برنامه را متوقف کنید (`ss -lntup`) یا پورت را عوض کنید. هر دقیقه دوباره امتحان می‌شود. |
| `xray did not stay up: …` / `sing-box did not stay up: …` / `xray stopped; starting it again` / `sing-box stopped; starting it again` | موتور بعد از شروع بسته شد. پنل به حالتی که کار می‌کرد برمی‌گردد و بعد از یک دقیقه دوباره امتحان می‌کند. | `journalctl -u wui-xray -n 50` یا `journalctl -u wui-singbox -n 50`. |
| `sing-box refused the config: …` | sing-box تنظیمات را رد کرد؛ نمونهٔ در حال اجرا ادامه می‌دهد. | متن، فیلد را نام می‌برد؛ معمولاً مسیر گواهی یا قاعدهٔ لایه‌گذاری. |
| `starting xray: …` / `starting sing-box: …` / `writing the xray config: …` / `writing the sing-box config: …` / `writing the xray unit: …` / `writing the sing-box unit: …` | عامل نتوانست موتور را راه بیندازد. | `journalctl` یونیت موتور. |
| `preparing geo data: …` / `a geosite/geoip rule is set but … is not in …; place it there or set geo data to automatic` / `fetching …: …` / `the download was empty` / `the file is larger than the …-byte ceiling` | فایل‌های geo. | بگذاریدشان، یا منبع را بررسی کنید. |
| `adding devices: …` / `removing devices: …` / `building the devices to add: …` | xray یک تغییر زنده را نپذیرفت؛ در دور بعد دوباره راه می‌افتد. | اگر تکرار شد لاگ xray را ببینید. |
| `a device cut off is still connected and nothing else ends it; restarting xray` | مشتریِ قطع‌شده روی اتصال بازی مانده بود که کرنل نتوانست ببندد. | کاری لازم نیست: همهٔ کاربران xray لحظه‌ای بعد دوباره وصل می‌شوند. |
| `could not end the connections of devices cut off` / `this server's kernel cannot end a connection` | مشتریِ قطع‌شده ممکن است تا راه‌اندازی دوبارهٔ xray روی اتصال باز بماند. | کاری لازم نیست؛ اگر علت کرنل باشد، کرنل تازه‌تر آن‌ها را فوراً می‌بندد. |
| `an xray device was left out: it has no identity` (log) / `an xray device was left out: its identity is not unique` (log) | دستگاهی آسیب‌دیده. | حذف و دوباره اضافه‌اش کنید. |
| `could not read the panel's routing for native xray; this inbound keeps its own` (log) | دیتابیس خوانده نشد. | دیتابیس پنل را بررسی کنید. |
| `reading the panel's state: …` / `the panel's state was refused: …` / `state version …, this build reads …` | عامل و پنل با هم نمی‌خوانند. | بعد از به‌روزرسانی، عامل را دوباره راه بیندازید. |
| `could not read xray's usage` (log) / `could not read sing-box usage` (log) / `could not read MASQUE usage` (log) / `could not write the report` (log) | شمارش در یک دور شکست خورد. | موتور و دیسک را بررسی کنید. |
| `reconciling the MASQUE server: …` / `opening the tunnel device: …` / `listening on udp …: …` / `the inbound carries no certificate` / `loading the certificate: …` / `enabling ip forwarding: …` / `has no host address` | یک اینباند MASQUE بالا نیامد. | پورت UDP، `/dev/net/tun`، گواهی یا ساب‌نت. |
| `a device has no valid overlay address; skipped` (log) / `could not proxy a device` (log) / `could not assign an address` (log) / `could not advertise the route` (log) / `the MASQUE listener stopped` (log) | نشست‌های MASQUE. | `error=` علت را می‌گوید. |
| `protocol "…"` | پنجرهٔ QR یا اطلاعات مشتری‌ای با دستگاه sing-box یا MASQUE؛ محدودیت نسخهٔ 3.4.4. | از صفحهٔ سابسکریپشن مشتری استفاده کنید. |

## میزبان‌ها و گروه‌های میزبان {#hosts-and-host-groups}

| پیام | معنی | چه کنید |
|---|---|---|
| `a host has to belong to an interface` / `there is no interface …` | میزبان تونلی را نام نمی‌برد، یا تونلی که دیگر نیست. | تونل را انتخاب کنید. |
| `give the host a name so the list can be read later` / `give the host a name; it is what the config is called` | میزبان نام ندارد. | نامی بدهید. |
| `a host needs the address customers will dial` / `"…" is not a host name or address` / `"…" is not an address` | فیلد آدرس خالی است یا میزبان نیست. | نام میزبان یا IP. |
| `… is not a port number` | پورت بیرون از بازه است. | 1–65535، یا 0 برای گرفتن پورت تونل. |
| `… already has a host called "…"` | نام میزبان‌ها در یک اینترفیس یکتاست. | نام دیگری. |
| `the name is longer than 256 characters` / `the description is longer than 64 characters` | یک فیلد میزبان زیادی بلند است. | کوتاهش کنید. |
| `"…" is not a format; the formats are …` | حذف فرمت کانفیگی که وجود ندارد. | یکی از فرمت‌های فهرست. |
| `… should be just a hostname or address; the port goes in its own field` | آدرس همراه پورت یا scheme تایپ شده. | آنجا فقط نام یا آدرس بنویسید، و پورت را در **پورت**. |

### مقادیر AmneziaWG {#amneziawg-values}

| پیام | معنی | چه کنید |
|---|---|---|
| `no line breaks or #` / `text outside a tag; every part is a tag such as <b 0x01ff> or <r 16>` / `a tag is not closed with >` / `an empty or malformed tag` / `<b> takes bytes in hex, as <b 0x01ff>` / `<t> takes nothing` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` / `an empty packet` / `the packet is … bytes; at most … fits the link` | یک بستهٔ I1-I5 غلط نوشته شده. | برچسب را اصلاح کنید، یا پروفایل تازه بسازید. |
| `no AmneziaWG profile fits MTU … beside this server's other tunnels` / `a profile is … or …` | ساختن پروفایل. | MTU کمتر. |
| `… is not whole bytes in hex` / `… takes a length, as …` / `the length is 1 to …` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` | یک بستهٔ امضا (I1 تا I5) غلط نوشته شده. | برچسبِ نام‌برده را اصلاح کنید، مثل `<b 0xf6ab>` یا `<r 16>`. |

## خروجی‌ها، بالانسرها و مسیریابی {#outbounds-balancers-and-routing}

| پیام | معنی | چه کنید |
|---|---|---|
| `an outbound needs a tag; routing rules refer to it by that name` | خروجی تگ ندارد. | تگی بدهید. |
| `a tag can only contain letters, digits, - and _ (found "…")` / `that tag is too long` | تگ قواعد را رعایت نکرده. | حرف، رقم، `-` و `_`، کوتاه‌تر. |
| `"…" is the name of a built-in outbound` | `direct` و `block` رزرو شده‌اند. | تگ دیگری. |
| `an outbound called "…" already exists` / `an outbound is already called "…"` | تگ‌ها یکتایند. | تگ دیگر. |
| `"…" is not an outbound kind this panel serves` | پنل آن نوع را اجرا نمی‌کند. | یکی از نوع‌های فرم. |
| `an outbound of this kind needs an address to reach` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | آدرس نیست یا بدشکل است. | آدرس کامل با پورت را بنویسید. |
| `a WireGuard hop needs the upstream peer's public key` / `that is not a WireGuard key` | کلید ۴۴ کاراکتر base64 است. | کلید را از کانفیگ upstream بچسبانید. |
| `an OpenVPN outbound needs the client profile (.ovpn)` / `the OpenVPN profile has no remote line` | پروفایل OpenVPN نیست یا سروری ندارد. | کل پروفایل را بچسبانید. |
| `a … outbound needs its outbound object; paste the JSON or a share link` | خروجی پیکربندی ندارد. | آن را یا یک لینک اشتراک بچسبانید. |
| `not a share link, a WireGuard configuration, an OpenVPN profile or an Xray outbound` / `nothing to import` | جعبهٔ import متن را نشناخت. | یکی از آن‌ها، کامل. |
| `that … link is malformed` / `that vmess link is not base64` / `that vmess link does not carry JSON` / `that ss link has no host and port` / `that is not valid JSON: …` | لینک اشتراکی که parse نمی‌شود. | دوباره از منبعش کپی کنید. |
| `"…" links are not something this panel can run` / `protocol "…" is not one this panel can run` | scheme‌ای که پنل موتوری برایش ندارد. | پروتکلی را به کار ببرید که فرم پیشنهاد می‌کند. |
| `an MTU of … is outside the usable range of 576 to 1500` / `a keepalive of … seconds is outside 0 to 65535` / `"…" is not a range; it should look like 0.0.0.0/0` | یک مقدار خروجی WireGuard بیرون از بازه یا بدشکل است. | مقدارِ نام‌برده را اصلاح کنید. |
| `"…" does not resolve, so there is nothing to test` / `give a domain or address to test` / `"…" is not a member of …` | پنجرهٔ آزمایش. | نام و فهرست اعضا را بررسی کنید. |
| `could not bring up an outbound hop` (log) / `outbound hop process died; restarting` (log) | پروسهٔ hop شکست خورد. | `error=` می‌گوید: کلید بد، upstream غیرقابل‌دسترس، باینری غایب. |
| `a balancer needs a tag; rules refer to it by that name` / `a balancer called "…" already exists` | بالانسر تگ ندارد، یا تگ گرفته شده. | تگ دیگر. |
| `a balancer needs at least one outbound to send traffic to` / `there is no outbound called "…"` / `"…" has no device to balance over; a balancer's members are hops` | اعضا باید خروجی‌های از نوع هاپِ موجود باشند. | یک خروجی هاپ موجود را عضو کنید. |
| `"…" is not a strategy; use random or leastPing` | استراتژی ناشناخته است. | `random` یا `leastPing`. |
| `"…" has no device; the fallback has to be a hop` | fallback هاپ نیست. | یک خروجی هاپ انتخاب کنید. |
| `balancer "…" still includes "…"; remove it from the balancer first` / `… routing rule(s) still send traffic to "…"; change or remove them first` | حذف چیزی که هنوز ارجاع دارد. | اول ارجاع‌ها را بردارید. |
| `"…" is built in and cannot be removed` | خواسته شده یک خروجی داخلی حذف شود. | می‌ماند؛ قواعد را جای دیگر ببرید. |
| `give the rule a comment so the list can be read later` | قاعده‌ها نام لازم دارند. | توضیح را پر کنید. |
| `the outbound JSON is not valid: …` / `the JSON says protocol … but the outbound is …` | خروجیِ چسبانده‌شده. | اصلاحش کنید. |
| `that wireguard link is malformed` / `the WireGuard file needs PrivateKey, a peer PublicKey and an Endpoint` | وارد کردن WireGuard. | کل فایل یا لینک را بچسبانید. |
| `a WireGuard hop needs the private key this server presents to the upstream peer` / `a WireGuard hop needs the address the upstream issued this server, such as 10.2.0.2/32` / `it should look like 10.2.0.2/32` / `a password was given with no username` | فیلدهای خروجی. | پرشان کنید. |
| `already exists as a built-in outbound and cannot be created again` / `is built in and cannot be switched off; rules would have nowhere to point` | خروجی‌های داخلی می‌مانند. | تگ دیگری به کار ببرید. |
| `is not a split-tunnel mode; use …` / `is not a domain name or an address` / `the tunnel cannot be the blocked outbound; pick an exit traffic can leave through` / `is switched off, so the split tunnel would route nothing` / `is switched off; everything not matched by a rule would stop working` / `does not look like a domain name; enter just the name, as in example.com` | صفحهٔ مسیریابی. | خروجیِ روشن و نام ساده انتخاب کنید. |
| `is not one the router matches` / `icmp has no ports to match` / `ends before it starts` / `or one of the named groups (…)` / `country lists are not available on this panel` / `is not a country code` / `no list is published for …` | مقدارهای یک قاعدهٔ مسیریابی. | مقدار را اصلاح کنید. |
| `the test URL answered …` / `this hop has no routing mark yet` / `nothing to send through a … outbound` / `the trace did not say where the request came from` / `a WireGuard hop can only be probed on Linux` / `probing is not available` | آزمایش یک خروجی. | هاپ قطع است یا قابل آزمایش نیست؛ آدرس تست را بررسی کنید. |
| `the longest interval is a week` / `is a private address; turn on "Allow private address" to use it` / `the URL answered …` / `no outbounds found at this URL` / `expected a JSON array of outbounds` / `still carry routing rules and were kept` | اشتراک‌های خروجی. | آدرس و بازه را بررسی کنید؛ اول قواعد را بردارید. |
| `log in to NordVPN first` / `log in to PIA first` / `enter the PIA username and password` / `pick a country` / `PIA did not return a token` / `the PIA token has expired; log in again` / `PIA rejected the token; log in again` / `that server is not in PIA's list` / `the PIA server could not be reached: …` / `the selected server does not advertise a NordLynx public key` / `NordVPN did not return a NordLynx private key` | خروجی‌های NordVPN و PIA. | دوباره وارد شوید، یا سرور دیگری انتخاب کنید. |
| `a WARP+ key is 26 characters` / `no WARP device is registered` / `register a WARP device first` / `WARP answered without a device id and token` | WARP. | دستگاهی ثبت کنید؛ کلید را بررسی کنید. |
| `is OpenVPN, which xray cannot carry; its customers on this node leave from the node itself` / `an outbound is left out of native xray routing; xray cannot carry it` (log) / `a routing rule is left out of native xray; its outbound is gone or disabled` (log) | xray نمی‌تواند آن خروجی یا قاعده را به کار ببرد. | نوع خروجی دیگری به کار ببرید. |
| `the kernel does not support policy routing here (…)` / `packet marking and policy routing are Linux-only, and this panel is running on …` / `customers cannot reach anything outside the tunnel until this is applied: …` (log) | کرنل نمی‌تواند بر اساس قاعده مسیر بدهد. | یک کرنل معمولی لینوکس؛ `error=` علت را می‌گوید. |
| `the rule matches nothing as written; fill in at least one criterion` | همهٔ فیلدهای تطبیق خالی‌اند. | دست‌کم یکی از مبدأ، مقصد، دامنه، پورت، مشتری، گروه، اینترفیس. |
| `"…" is not a network the router matches; use tcp, udp or icmp` / `icmp has no ports; drop the ports or pick tcp or udp` | شبکه یا پورت‌ها با قاعده جور نیستند. | `tcp`، `udp` یا `icmp`؛ با `icmp` پورت نه. |
| `there is no outbound or balancer called "…"` | قاعده مقصدی را نام می‌برد که وجود ندارد. | از فهرست انتخاب کنید. |
| `a client is named by id here, and "…" is not one` / `an interface is named by id here, and "…" is not one` / `there is no interface with id …` | قانون‌ها مشتری و تونل را با شماره صدا می‌زنند. | آی‌دی از فهرست. |
| `"…" is a balancer; the default has to be an outbound. Point a rule at the balancer instead` | یک بالانسر به‌عنوان پیش‌فرض انتخاب شده. | یک خروجی انتخاب کنید. |
| `"…" has no dot in it, so it is not a domain name` / `"…" is too long to be a domain name` | متن نام دامنه نیست. | مثل `example.com`. |
| `unknown domain strategy "…"` / `unknown query strategy "…"` | استراتژی DNS ناشناخته است. | یکی از مقدارهای فرم. |
| `DNS needs at least one server to forward to` / `DNS server …: port … is out of range` | تنظیمات DNS ناقص است. | سروری اضافه کنید؛ پورت 1 تا 65535. |
| `traffic routing inactive: outbounds and routing rules are stored but not applied` (log) | موتور مسیریابی بالا نیامد (`nftables` و `CAP_NET_ADMIN` لازم دارد). | آنچه `error=` می‌گوید را درست کنید؛ تا آن موقع ترافیک مستقیم می‌رود. |
| `that vless link is malformed` / `that trojan link is malformed` / `that ss link is malformed` / `that hysteria2 link is malformed` / `that proxy link is malformed` | لینک چسبانده‌شده ناقص یا آسیب‌دیده است. | کل لینک را دوباره از همان‌جا کپی کنید. |
| `… is not an address or range; it should look like 10.2.0.2/32` | آدرس تونلِ خروجی WireGuard بدشکل است. | آدرسی که ارائه‌دهنده داده، همراه `/32`. |
| `port range … is not usable` | پورت‌های قاعدهٔ مسیریابی بدشکل‌اند. | مثل `443`، `80,443` یا `1000-2000`. |

## تنظیمات سابسکریپشن {#subscription-settings}

| پیام | معنی | چه کنید |
|---|---|---|
| `"…" is already used by the panel itself` / `the path cannot start with /api/, which the panel serves` | مسیر سابسکریپشن روی پنل سایه می‌انداخت. | مسیر دیگری، مثل `/subscribe/`. |
| `a path can only contain letters, digits, - and _ (found "…")` / `that path is too short to be worth having` | مسیر قواعد را رعایت نکرده. | دست‌کم دو نویسه. |
| `an update interval of … hours is outside the useful range of 1 to 168` | بازه بیرون از حد است. | 1 تا 168. |
| `"…" is not a template; choose one of …` | این قالب وجود ندارد. | یکی از قالب‌های فهرست. |
| `that notice is too long` / `that title is too long` | متن سابسکریپشن زیادی بلند است. | کوتاهش کنید. |
| `a certificate and its key go together` | یکی از دو مسیر بدون دیگری. | هر دو، یا هیچ‌کدام. |
| `"…" is not an IP address` | آدرس گوش دادن. | یک آدرس، یا خالی برای همه. |
| `… is not a port number` | پورت بیرون از بازه است. | 1-65535. |
| `a subscription needs a URL to fetch` / `that is not an http or https URL` / `too many redirects` / `outbound subscription fetch failed` (log) | سابسکریپشن‌های outbound. | URL را در مرورگر چک کنید. |
| `subscription certificate is unusable; serving it plain` (log) | فایل‌های گواهی لیسنر سابسکریپشن خوانده نشدند. | مسیر یا مجوز را درست کنید (`chown wui`). |
| `subscription listener failed` (log) | پورتش bind نشد. | پورت دیگر، یا آزادش کنید. |
| `this should be the full public address, beginning with http:// or https://` / `this should be a full address, beginning with http:// or https://` / `is not a path the service can answer on` | آدرس یا مسیر سابسکریپشن. | اصلاحش کنید. |
| `unknown format; it is conf, base64, links, zip or wui` (400) | `?format=` روی لینک سابسکریپشن. | یکی از همین‌ها. |
| `this subscription has several files and no links; open this link in a browser, or add ?format=zip` | یک برنامهٔ پراکسی درخواست داده و هیچ‌کدام از فایل‌ها لینکی ندارند که بخواند؛ پروتکل‌های sing-box برای برنامه‌ها فهرست نمی‌شوند. | لینک‌ها را از صفحهٔ مشتری کپی کنید. |
| `no such subscription` / `no subscription token` / `no such device on this subscription` | لینک غلط است یا عوض شده. | لینک فعلی را برای مشتری بفرستید. |

## تنظیمات پنل {#panel-settings}

| پیام | معنی | چه کنید |
|---|---|---|
| `panel port … is out of range` | پورت بیرون از بازه است. | 1–65535. |
| `owner port … is out of range` / `the owner's port must differ from the panel's port` | **پورت مالک**: پورتی فقط برای مالک. | ۱ تا ۶۵۵۳۵، و نه خودِ پورت پنل؛ ۰ خاموشش می‌کند. |
| `listen IP "…" is not an address` | آدرس listen یک IP نیست. | یک آدرس، یا خالی. |
| `the URI path is one segment, like /panel/` | مسیر پایه وسطش اسلش دارد. | یک بخش. |
| `session duration must be between 1 and … minutes` / `page size must be between 0 and 1000` | عدد بیرون از بازه است. | عددی در بازه بنویسید. |
| `unknown language "…"` / `unknown time zone "…"` / `unknown calendar "…"` / `unknown log level "…"` / `unknown log format "…"` | مقدار را پنل نمی‌شناسد. | یکی از مقدارهای فرم. |
| `trusted proxy "…" is not an address or a CIDR` | ردیف آدرس یا بازه نیست. | مثل `10.0.0.5` یا `10.0.0.0/8`. |
| `the collection interval is 0 to 3600 seconds` / `the online window is 10 to 86400 seconds` / `the probe interval is 10 to 86400 seconds` / `the stale TTL cannot be negative` | یک بازهٔ موتور بیرون از حد است. | مقداری در بازه بنویسید. |
| `expiry must be between 0 and … days` / `device limit must be between 1 and …` | پیش‌فرض‌های مشتری تازه. | عددی در بازه. |
| `backup interval must be between 0 and … hours` / `keep between 0 and 365 backups` | یک عدد بکاپ بیرون از بازه است. | عددی در بازه بنویسید. |
| `notifications need a chat id` / `unknown bot language "…"` / `notification thresholds cannot be negative` / `a threshold is a percentage, 0 to 100` / `notification time: …` | تنظیمات تلگرام. | فیلدِ نام‌برده را اصلاح کنید؛ زبان ربات `en` یا `fa`. |
| `backup time: …` / `… is more often than a backup may be taken, once every … minutes` / `… does not come round within a year` / `choose when the automatic backup is sent` | تنظیمات ← تلگرام ← بکاپ: زمانی که ربات نمی‌تواند رعایتش کند، یا روشن بدون زمان. | یکی از زمان‌های پیشنهادی، یا یک خط crontab نه بیشتر از هر ۱۰ دقیقه. |
| `could not take the automatic backup` / `could not send the automatic backup` (log, and said in the chat) | آرشیو ساخته نشد، یا تلگرام نپذیرفت: بالاتر از 50 مگابایت اصلاً فرستاده نمی‌شود. | `error=`؛ دیتابیس بزرگ را از خود پنل دانلود کنید. بعدی در وقت بعدی می‌رود. |
| `could not read when the last automatic backup went` / `could not record when the automatic backup went` (log) | دیتابیس خوانده یا نوشته نشد. | دیتابیس را بررسی کنید: فضای دیسک، مجوزها. |
| `the Bale bot needs a chat id` / `unknown Bale bot language "…"` / `Bale report time: …` / `Bale backup time: …` | تنظیمات ← ربات بله: بدون چت روشن شده، یا زبان یا ساعتی که نمی‌تواند به کار ببرد. | شناسهٔ چت را پر کنید؛ `en` یا `fa`؛ ساعتی که فرم پیشنهاد می‌کند. |
| `the Telegram API server must begin with http:// or https://` / `the external traffic URI must begin with http:// or https://` / `the test URL must begin with http:// or https://` | آدرس scheme ندارد. | با `http://` یا `https://` شروعش کنید. |
| `a mail server is required to send email` / `a from address is required to send email` / `at least one recipient is required to send email` / `mail port … is out of range` / `unknown mail encryption "…"` | تنظیمات ایمیل ناقص است. | فیلدِ نام‌برده را پر کنید. |
| `could not deliver a notification` / `telegram bot could not send` / `telegram bot could not poll` (log) | تلگرام در دسترس نبود، یا توکن غلط است. | `error=`: 401 یعنی توکن بد؛ timeout یعنی شبکه. |
| `notifications are not available` / `backups are not available` / `the Bale bot is not available` | پنل بدون آن بخش شروع شده. | لاگ شروع را بررسی کنید. |
| `is not an interval like 30m or 6h` / `a crontab line has 5 or 6 fields, … has …` / `bad step in …` / `bad range in …` / `is out of range in …` | یک زمان‌بندی. | خط crontab را اصلاح کنید. |

## نودها {#nodes}

| پیام | معنی | چه کنید |
|---|---|---|
| `a node needs a name` / `a node called "…" already exists` | نام نیست یا تکراری است. | نام دیگر. |
| `a node needs an address` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | آدرس نود نیست یا بدشکل است. | آدرس کامل پنل دیگر، با پورت. |
| `"…" is a private address; turn on …` | آدرس loopback یا خصوصی به‌عنوان نود رد شد. | آدرس عمومی، یا نودهای خصوصی را در تنظیمات فعال کنید. |
| `a node needs an access token. Create one on that …` / `an access token is needed` | نود توکن ندارد. | روی پنل دیگر: API ← توکن تازه. |
| `pinning needs a certificate to pin. Fetch it from the node, or paste a sha256/… fingerprint` | پین کردن بدون گواهی انتخاب شده. | گواهی را بگیرید، یا اثرانگشت را بچسبانید. |
| `there is no server with id …` / `this panel's own entry cannot be removed` | سرور دیگر نیست، یا خود همین پنل است. | صفحه را دوباره بارگذاری کنید؛ این پنل حذف نمی‌شود. |
| `this node only accepts a managing panel that presents a client certificate` (401) / `that client certificate was not signed by the authority this node trusts` | نود mTLS می‌خواهد و این پنل گواهی نداد، یا گواهی اشتباه داد. | تنظیمات ← نودها در هر دو طرف: گواهی را دوباره رد و بدل کنید. |
| `node became unreachable` / `node is not in step with this panel` (log) | نود جواب نمی‌دهد، یا دیتایش واگرا شده. | پنل خودِ نود را چک کنید؛ در poll بعدی sync می‌شود. |
| `node address is plain HTTP; its token travels unencrypted` (log) | به نود بدون TLS وصل می‌شود. | به نود گواهی بدهید و `https://` به کار ببرید. |
| `the TLS name is a host name: letters, digits, dots and hyphens, up to 253` / `the address must start with http:// or https://` / `a node is a W-UI, 3x-ui or Pasarguard panel` / `a node's certificate is either verified, pinned, or not checked at all` / `the allowance can start again on day 1 to 28 of the month, or 0 to never reset` / `a coefficient of … would charge nothing for traffic through this server` / `a coefficient of … charges a hundred times what the customer used` | یک مقدار فرم نود. | اصلاحش کنید. |
| `a 3x-ui node needs an API token. Make one on that panel under Settings, API tokens, then paste it here` / `a Pasarguard node needs an API key. Make one on that panel under API keys, then paste it here` / `give it an API token, or a username and password` / `3x-ui before 2.8 has no API token: give it the panel's username and password` / `3x-ui 3.1 and later is reached by API token: make one under Settings, API tokens` | ورود به پنل دیگر. | همان کاری که پیام می‌گوید. |
| `customer file(s) are on …; take them off it first, so their clients there are removed` / `this panel's own entry cannot be edited` / `give the token a name so you know what it is for` | حذف یا ویرایش نود، یا توکن. | همان کاری که پیام می‌گوید. |
| `that address is inside this server's own network` / `no usable address for …` / `is not an address this panel can dial` | آدرس نود خصوصی است یا پیدا نمی‌شود. | آدرس عمومی، یا نودهای خصوصی را مجاز کنید. |
| `could not reach it: …` / `it answered …` / `the token was refused; issue a new one on that panel` / `it answered, but not like a W-UI panel` / `it refused: …` / `that panel is older than this one` / `it has no node endpoint` / `it answered, but not like a 3x-ui panel` / `it answered, but not like a Pasarguard panel` / `the API key was refused; make a new one on that Pasarguard panel under API keys` / `the API token was refused; make a new one on that 3x-ui panel under Settings, API tokens` / `the username or password was refused` / `nothing answered there; the address needs that panel's secret path, as in its access URL` / `it refused the sign-in itself (403)` | آزمایش یا همگام‌سازی نود. | آدرس، توکن، و اینکه پنل دیگر روشن و به‌روز است را بررسی کنید. |
| `the node presented no certificate at all` / `the node's certificate is not the one pinned for it: expected …, it presented …` / `this node is set to accept one certificate, but no fingerprint is stored for it` / `there is no certificate to read: … is not an https address` / `that does not look like a certificate: paste the whole block, from BEGIN CERTIFICATE to END CERTIFICATE` / `this panel has no client certificate yet; open the node's settings and copy the authority once, which mints it` | TLS نود. | گواهی را دوباره بگیرید، یا تنظیم را درست کنید. |
| `this panel updates itself from its own page, not as a node` | خواسته شده همین سرور به‌عنوان نود به‌روز شود. | از **نمای کلی** به‌روز کنید. |
| `this panel cannot read another panel's users` / `users are brought in only from a 3x-ui or Pasarguard node` / `users are brought in only from a W-UI, 3x-ui or Pasarguard node` / `did not hand its customers over` / `cannot hand its customers over until its panel is updated to this version` / `nothing to hand over` / `a tunnel without both ids` / `may have been handed over already` | آوردن کاربران از نود. | نود را به‌روز کنید؛ پیش از تلاش دوباره، پیام را دنبال کنید. |
| `inbounds are made here only on 3x-ui and Pasarguard nodes` / `this panel cannot make inbounds on …` / `an inbound needs a name` / `is a … panel: choose one of its protocols` / `a port is from 1 to 65535` / `port … is already an inbound's on …` / `an inbound tagged … is already on that Pasarguard panel` / `the Pasarguard panel has no core to put the inbound in` / `the Pasarguard panel refused the inbound: …` / `the 3x-ui panel refused the inbound: …` / `has no … inbound` | ساختن اینباند روی پنل دیگر. | مقدار را اصلاح کنید، یا آن پنل را ببینید. |
| `its xray did not run with this inbound` / `its xray did not run with the outbound … (…); its settings were put back as they were` / `its xray is not running: …` / `it refused the xray settings: …` / `its subscription service is off; turn it on under Settings, Subscription, where its links come from` / `before 3.1 a client's links come from the panel's settings, read signed in: give it the panel's username and password too` / `before 3.3 its xray settings are reached signed in: give it the panel's username and password too, for the outbound` / `it gave no subscription link` / `none of its nodes is connected` / `it has no node of its own to carry anything` | چیزی روی پنل دیگر. | همان‌جا درستش کنید. |
| `a node needs an access token. Create one on that panel under Settings, then paste it here` | فیلد توکن خالی است. | روی پنل نود یک توکن API بسازید و بچسبانید. |
| `the username or password was refused by the Pasarguard panel` / `the username or password was refused (a panel with two-factor sign-in needs an API token instead)` | پنل نود ورود را نپذیرفت. | اصلاحشان کنید؛ اگر آن پنل ورود دومرحله‌ای دارد، توکن API به کار ببرید. |
| `it refused the sign-in itself (403); check the address and that this panel's address may sign in there` | پنل 3x-ui درخواست را پیش از دیدن رمز مسدود می‌کند. | آدرس و مسیر پایه‌اش، و محدودیت IP آن پنل را بررسی کنید. |
| `… answered but presented no certificate` | آدرس بدون TLS جواب می‌دهد، پس گواهی‌ای برای پین کردن نیست. | پورت HTTPS، یا آدرس `http://` به کار ببرید. |
| `port … is already an inbound's on that Pasarguard panel` | دو اینباند نمی‌توانند یک پورت را آنجا داشته باشند. | پورت دیگر. |
| `this panel cannot hold another panel's inbounds` | اینباند 3x-ui یا Pasarguard به پنلی فرستاده شده که خودش نود است. | از پنل اصلی بسازیدش. |
| `it has no subscription id there, so that panel gives it no links` | کلاینت روی پنل 3x-ui شناسهٔ اشتراک ندارد. | روی آن پنل به او بدهید. |
| `the outbound … could not be read for xray` / `its xray settings could not be read` | خروجی‌ای که برای ترافیک نود به کار می‌رود آسیب دیده. | در **خروجی‌ها** بازش کنید، اصلاح و ذخیره کنید. |
| `a tunnel named is not one of this panel's own; it may have been handed over already` / `the handover leaves out …; a tunnel goes with every customer on it` | واگذاری تونل‌ها به نود دیگر با آنچه روی این پنل هست نمی‌خواند. | صفحه را دوباره بارگذاری و واگذاری را از نو شروع کنید. |
| `…, brought in from that panel, is no longer there` | آنچه از نود آورده شده بعداً آنجا حذف شده. | دوباره import کنید. |

## بکاپ و بازگردانی {#backup-and-restore}

| پیام | معنی | چه کنید |
|---|---|---|
| `"…" is not a backup file` / `"…" not found` | نام یکی از ماها نیست، یا رفته. | از فهرست انتخاب کنید. |
| `"…" is not a gzip archive` / `"…" is damaged: …` | دانلود ناقص یا فایل اشتباه. | دوباره دانلود کنید. |
| `"…" holds no database, so it is not a W-UI backup` | آرشیو نه `wui.db` دارد نه دامپ قابل حمل. | آرشیو W-UI نیست. |
| `"…" contains a file far too large to be one of ours` / `"…" expands to more than this can restore` | محافظ اندازه در برابر آرشیو دست‌ساز. | بررسی کنید فایل بکاپ W-UI است. |
| `"…" tries to write outside the data directory` | path traversal در آرشیو. | آرشیو W-UI نیست. |
| `the uploaded file is empty` | چیزی نرسیده. | فایل را دوباره بفرستید. |
| `could not save the current state before restoring: …` | کپی ایمنی شکست خورد، پس چیزی بازگردانی نشد. | فضای دیسک، یا مجوز پوشهٔ بکاپ. |
| `this backup was written by a newer panel (format …); update first` | دامپ قابل حمل جدیدتر از فهم این پنل است. | `w-ui update`، بعد بازگردانی. |
| `not a portable backup: …` | `wui-export.json` خوانده نمی‌شود. | بکاپی که همین پنل ساخته به کار ببرید. |
| `the restored backup could not be loaded into the database; the panel is running on the data it had` (log) | دامپ import نشد؛ به‌صورت `.restore-import.json.failed` نگه داشته شد. | `error=` جدول و ستون را می‌گوید؛ گزارشش کنید. |
| `the archive holds neither a database file for this engine nor a portable dump; only the other files are restored` (log) | آرشیو قدیمی در موتور دیگر بازگردانی شد. | در یک پنل SQLite بازگردانیش کنید، آن‌جا بکاپ تازه بگیرید، همان را بازگردانی کنید. |
| `restored, but this server's own addresses could not be put back` (log) | آدرس‌های آرشیو ماندند. | endpoint هر اینترفیس را چک کنید. |
| `scheduled backup failed` / `could not snapshot the database; archiving the live file instead` (log) | بکاپ خودکار، یا کپی دیتابیسش، شکست خورد. | فضای دیسک یا مجوزها؛ دومی فقط یک هشدار است. |
| `backup: the database could not be copied, so no backup was written; see the log for why` | نه اسنپ‌شات سازگار SQLite گرفته شد و نه دامپ قابل‌حمل. بکاپ نوشته نمی‌شود، به‌جای اینکه بدون دیتابیس نگه داشته شود که بازگردانی ردش می‌کند. گزارش تلگرام هم همین را می‌گوید. | خطوط لاگ درست قبل از آن را بخوانید؛ معمولاً دیسک پر (`df -h /var/backups`) یا دیتابیسی که پنل نمی‌تواند بخواند. |
| `a backup password is at least … characters` / `this archive is encrypted; set its backup password under Settings → Backup first` / `the backup password does not open this archive, or the file was changed` / `not an encrypted archive` / `the archive is too short to be one: …` | رمز بکاپ. | رمزی را بگذارید که آرشیو با آن ساخته شده. |
| `holds no files` / `cannot be restored: …` / `the archive contains an entry with no name` / `the archive contains an absolute path (…); it was not written by this panel` / `the uploaded file is larger than … MB, the largest backup this panel reads` | آرشیو مال ما نیست، یا زیادی بزرگ است. | آرشیوی که همین پنل نوشته به کار ببرید. |
| `the backup's database copy is damaged or incomplete` / `not a W-UI database dump` / `it ends before it is complete` / `it ends inside table …` / `the backup's database file is damaged: …` / `the backup's database file cannot be opened: …` / `the backup's database file cannot be read: …` / `the database did not take the backup exactly` | دیتابیس داخلش آسیب دیده. | بکاپ دیگری به کار ببرید. |
| `this backup was written by a newer panel (dump format …); update the panel first` / `with changes to the database this panel does not know; update this panel first` | بکاپ جدیدتر است. | `w-ui update`، بعد بازگردانی. |
| `holds a NUL character, which PostgreSQL cannot store; remove it on the panel the backup came from` | انتقال به PostgreSQL. | آن متن را روی پنل مبدأ ویرایش کنید. |
| `its database copy is out of order at …` | آرشیو آسیب دیده. | بکاپ دیگری به کار ببرید. |
| `larger than the 50 MB Telegram accepts from a bot` | بکاپ برای فرستادن به تلگرام زیادی بزرگ است. | از **بکاپ** در پنل یا از `/var/backups/wui` بگیریدش. |

## بالا آمدن پنل {#starting-the-panel}

این‌ها فرایند را تمام می‌کنند؛ `journalctl -u wui -n 30` نشانشان می‌دهد.

| پیام | معنی | چه کنید |
|---|---|---|
| `another W-UI panel is already running here: …` `Two panels on one machine overwrite each other's firewall rules, and neither notices, so this one will not start` | نسخهٔ دومی استارت شده. | دیگری را متوقف کنید، یا از همان استفاده کنید. اجرای دستی `wui` وقتی سرویس بالاست همین را می‌دهد. |
| `config: WUI_LISTEN must not be empty` / `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; …` / `config: unknown database driver "…", want sqlite or postgres` / `config: WUI_DB_SOURCE is required for driver "…"` / `config: unsupported locale "…", want one of en, fa, zh, ru, tr` | محیط در `/etc/systemd/system/wui.service` یا `/etc/wui/*.env`. | متغیر را درست کنید. |
| `config: WUI_BASE_PATH "…" must be a single path segment` / `config: WUI_BASE_PATH "…" may only contain letters, digits, and - _ . ~` / `config: WUI_BASE_PATH may not be "…"; it collides with the API` | مسیر پایه قابل استفاده نیست. | یک بخش از حرف، رقم، `-`، `_`، `.`، `~`، نه `api`. |
| `config: WUI_TLS_CERT is set without WUI_TLS_KEY` / `config: WUI_TLS_KEY is set without WUI_TLS_CERT` / `config: the certificate and key do not form a usable pair: …` | فایل‌های TLS یک جفت قابل استفاده نیستند. | هر دو فایل، و جور با هم. |
| `config: WUI_COLLECT_INTERVAL is …, minimum is 1s` | بازه زیادی کوتاه است. | `1s` یا بیشتر. |
| `database: open …: …` | دیتابیس باز نشد. | SQLite: مجوز `/var/lib/wui`؛ PostgreSQL: سرور خاموش است یا `db.env` غلط؛ `w-ui` ← 25 ← 3. |
| `database: migrate: …` | اسکیما به‌روز نشد. | با همان خط گزارش کنید؛ راه برگشت، بازگردانی آخرین بکاپ است. |
| `http server: …` | پورت پنل bind نشد. | پورت دیگر، یا آزادش کنید (`ss -ltnp`). |
| `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; give the owner a port of their own or leave it empty` | پورت مالک همان پورت پنل است. | یکی را عوض کنید. |
| `keyfile: … is … bytes, not the … of a key this panel made` | یک فایل کلید در پوشهٔ داده آسیب دیده. | از بکاپ بازگردانی‌اش کنید. |
| `SQLite is in … mode, not WAL` | دیتابیس تغییر حالت نداد. | دیسک و مجوزها را بررسی کنید. |
| `logger: unknown level …` / `logger: unknown format …, want text or json` | `WUI_LOG_LEVEL` یا قالب. | اصلاحش کنید. |
| `frontend placeholder embedded; run npm run build in web/ and rebuild` (log) | باینری‌ای که بدون رابط وب ساخته شده. | از بیلد ریلیز استفاده کنید. |
| `created first admin account; this password is shown once` (log) | خطا نیست: دیتابیس تازه یک مدیر ساخت. | رمز را یادداشت کنید. |

## موتور اعمال محدودیت {#the-enforcement-engine}

| پیام | معنی | چه کنید |
|---|---|---|
| `this kernel has no nft_quota support` / `quota enforcement inactive: limits are recorded but not applied` | کرنل `nft_quota` ندارد، پس محدودیت حجم به polling می‌افتد و overshoot می‌کند. | کرنل استاندارد توزیع؛ `modprobe nft_quota`. صفحهٔ Overview حالت را نشان می‌دهد. |
| `…: nft not found on PATH; install nftables` / `…: cannot read the ruleset (needs CAP_NET_ADMIN): …` | ابزار فایروال نیست یا اجازه‌اش نیست. | نصاب nftables را نصب و توانایی را می‌دهد؛ یونیت دست‌ساز هر دو را لازم دارد. |
| `…: nftables is Linux-only and this panel is running on …` | سرور لینوکس نیست. | پنل را روی لینوکس اجرا کنید. |
| `rate limiting inactive: speed limits are recorded but not applied` / `this kernel has no HTB scheduler` | کرنل HTB ندارد. | کرنلی با `sch_htb`؛ تا آن موقع محدودیت سرعت اعمال نمی‌شود. |
| `something cleared our ruleset; rewriting it` / `the shaping hierarchy disappeared; rebuilding` (log) | برنامهٔ دیگری nftables یا tc را flush کرده. | پنل بازسازی کرد؛ پیدا کنید چه چیزی flush می‌کند (`ufw`، پنل VPN دیگر) و متوقفش کنید. |
| `enforce: reduced enforcement` | بخشی از ruleset اعمال نشد. | خط `error=`. |
| `this server has no journalctl, so only the panel's own buffer is available` / `this panel's user cannot read the system journal` | پنجرهٔ لاگ نمی‌تواند ژورنال سیستم را بخواند. | خطوط اخیر خود پنل را همچنان نشان می‌دهد. برای بقیه، دستور `usermod` داخل پیام را اجرا کنید؛ این کار به پنل اجازهٔ خواندن لاگ سرویس‌های دیگر را هم می‌دهد. |

## تونل‌ها در زمان اجرا {#tunnels-at-run-time}

| پیام | معنی | چه کنید |
|---|---|---|
| `wgdriver: WireGuard is only available on Linux` / `ovpndriver: OpenVPN is only available on Linux` | سرور لینوکس نیست. | پنل را روی لینوکس اجرا کنید. |
| `ovpndriver: openvpn is not installed` / `ovpndriver: /dev/net/tun is missing; load the tun module` | برنامه یا دستگاهی که تونل لازم دارد نیست. | نصاب را دوباره اجرا کنید، یا `modprobe tun`. |
| `ovpndriver: interface … has no certificates; recreate it` | PKI تونل رفته (از آرشیوی بدون آن بازگردانی شده، یا حذف شده). | تونل را حذف و دوباره بسازید؛ مشتری‌ها پروفایل جدید می‌گیرند. |
| `ovpndriver: the server process would not start` / `ovpndriver: the server process is not running (last pid …)` | OpenVPN بالا نیامد یا متوقف شد. | خروجی خود OpenVPN کنارش در `journalctl -u wui` است. |
| `wgdriver: awg syncconf …` / `wgdriver: configure …` | کرنل پیکربندی را رد کرد. | معمولاً آدرس تکراری یا کلید نامعتبر در یک peer؛ `error=` می‌گوید کدام. |
| `some peers were skipped because their keys could not be parsed` (log) | اکانت یک مشتری کلید بد دارد. | آن دستگاه را حذف و دوباره اضافه کنید. |
| `openvpn transport changed; every customer needs their configuration again` (log) | تونل بین UDP و TCP جابه‌جا شده. | پروفایل جدید بدهید. |
| `this server has used its whole transfer allowance; customers are off it` (log) | سهمیهٔ خودِ نود (تنظیمات ← نودها) تمام شده. | بالا ببرید یا منتظر ریست بمانید. |
| `a PPTP tunnel was made; its encryption has been broken for years` (log) | یک هشدار. | پروتکل دیگری را ترجیح دهید. |
| `tunnel has used its whole allowance; it is off until the allowance resets` (log) / `tunnel has reached its expiry; it is off` (log) | سقف یا انقضای خود تونل. | سقف را بالا ببرید، صفرش کنید یا تاریخ را جابه‌جا کنید. |
| `the root agent that runs L2TP, PPTP, IKEv2 and OpenConnect tunnels (wui-l2tp) is not answering` / `the PPP and IKEv2 service (wui-l2tp) is not answering` / `the tunnel service (wui-l2tp) is not answering` | سرویس اجرا نمی‌شود. | `systemctl status wui-l2tp.path wui-l2tp.service`. |
| `the tunnel lets no device in; turn on a way of signing in` / `the tunnel has no certificates; recreate it` / `the tunnel has no pre-shared key; recreate it` / `the tunnel has no certificate; recreate it` | تونل ناقص است. | همان کاری که پیام می‌گوید. |
| `installing strongSwan and its EAP plugins` / `installing strongSwan, xl2tpd and pppd` / `installing pptpd and pppd` / `installing ocserv` / `engine is starting` | اولین تونل از هر نوع برنامه‌هایش را نصب می‌کند. | چند دقیقه صبر کنید. |
| `apt-get install: …: …` / `install … yourself: this distribution (…) is not one the agent knows how to install for` / `still missing after installing: …` / `ocserv refused its configuration: …` / `ocserv did not come up; is the port free? …` / `ocserv refused its new configuration, the running one is kept: …` / `pppd is not installed` | لاگ عامل. | آنچه نام برده شده را درست کنید؛ `journalctl -u wui-l2tp`. |
| `needs AmneziaWG, and this kernel has no amneziawg module` / `already exists and is not a tunnel this panel can manage; give the interface a different name` / `already exists and belongs to another WireGuard configuration` / `ip (install iproute2)` / `tc is not installed (install iproute2)` / `already has a … qdisc that this panel did not create; leaving it alone` | تونل یا محدودیت سرعت راه نمی‌افتد. | آنچه نام برده شده را نصب کنید، یا نام را عوض کنید. |
| `this panel's user cannot read the system journal. To allow it, run: usermod -aG systemd-journal wui && systemctl restart wui` / `this server has no journalctl` / `could not read the system journal: …` | نمایشگر لاگ. | دستور را اجرا کنید، یا لاگ‌ها را با `journalctl` بخوانید. |
| `no swanctl configuration directory; is strongSwan's swanctl installed?` | strongSwan هست ولی بدون بخشی که پنل به کار می‌برد. | نصاب را دوباره اجرا کنید. |
| `ipam: address pool exhausted` (log) | همهٔ آدرس‌های تونل داده شده‌اند. | ساب‌نت بزرگ‌تر، یا تونل دیگر. |
| `required tool not installed` / `could not prepare the interface` | ابزارهای WireGuard نیستند، یا کرنل دستگاه را نپذیرفت. | نصاب را دوباره اجرا کنید؛ بقیهٔ خط می‌گوید کدام. |

## دستور `wui` {#the-wui-command}

| پیام | معنی | چه کنید |
|---|---|---|
| `setting: unknown subcommand …, want "show" or "set"` / `token: want "issue --name NAME"` / `admin: unknown subcommand, want "reset"` / `backup: want "create", "list" or "restore"` / `backup: unknown subcommand …` | دستور غلط تایپ شده. | `wui help`. |
| `setting set: nothing to change; see wui help` / `setting set: --cert and --key go together` / `setting set: --sub-cert and --sub-key go together` / `setting set: --sub-enable and --sub-disable contradict` / `setting set: --sub-port is not a port` | فلگ‌های `wui setting set`. | اصلاحشان کنید. |
| `admin reset: use --password or --password-stdin, not both` / `admin reset: --password-stdin was given nothing to read` / `admin reset: password must be at least 8 characters` | `wui admin reset`. | همان کاری که پیام می‌گوید. |
| `the installed panel's settings (…) are root's to read; run this with sudo` | دستور `wui` را کاربری اجرا کرده که اجازهٔ خواندن تنظیمات پنل را ندارد. | با `sudo` اجرا کنید. |
| `backup check: give the archive's path` / `backup restore: give the archive's path` | فایلی نام برده نشده. | مسیر را اضافه کنید. |
| `firewall-sync takes the panel's data directory` / `firewall-sync runs as root: the firewall is root's` / `l2tp-agent runs as root: pppd and xl2tpd will not start otherwise` / `pptpd runs as root: GRE and pppd need it` | دستور یک سرویس با دست اجرا شده. | سیستم این‌ها را اجرا می‌کند؛ `systemctl` به کار ببرید. |
| `xray-agent takes the panel's data directory` / `xray-agent runs only on Linux` / `xray-agent runs as root: xray and systemd need it` | عامل xray، اجرای دستی. | `systemctl status wui-xray-agent.path`. |
| `singbox-agent takes the panel's data directory` / `singbox-agent runs only on Linux` / `singbox-agent runs as root: sing-box and systemd need it` | عامل sing-box، اجرای دستی. | `systemctl status wui-singbox-agent.path`. |
| `masque-agent takes the panel's data directory` / `masque-agent runs only on Linux` / `masque-agent runs as root: the tunnel device and NAT need it` | عامل MASQUE، اجرای دستی. | `systemctl status wui-masque.path`. |
| `keygen takes no arguments` / `sign takes one file: wui sign <binary>` / `verify: want a binary and its .sig` / `set WUI_SIGNING_KEY to the private half from …` | امضای ریلیز خودتان. | همان کاری که پیام می‌گوید. |
| `installed …, but restarting the panel failed: …: …` | به‌روزرسانی سر جایش است ولی اجرا نمی‌شود. | `systemctl restart wui`. |

## نصاب {#the-installer}

| پیام | معنی | چه کنید |
|---|---|---|
| `run as root (sudo bash …)` | نصاب root می‌خواهد. | `sudo`. |
| `unsupported distribution: …` / `unsupported architecture: …` / `cannot read /etc/os-release; unsupported system` | فقط خانوادهٔ Debian/Ubuntu/RHEL روی amd64 یا arm64. | سیستم پشتیبانی‌شده‌ای به کار ببرید. |
| `unknown option: …` | فلگی که اسکریپت ندارد. | `bash install.sh --help`. |
| `--db must be sqlite or postgres, not …` | فلگ دیتابیس غلط است. | `--db sqlite` یا `--db postgres`. |
| `port … is already served by …; pass --port with a free one` | پورت پنل را چیز دیگری گرفته. | `--port N`، یا بگذارید خودش انتخاب کند. |
| `could not install base packages` / `wireguard-tools did not install; the panel cannot serve WireGuard without it` / `nft missing; quota enforcement cannot run without nftables` | apt/dnf شکست خورد. | شبکه و منابع پکیج را چک کنید؛ دستور نشان‌داده‌شده را دستی اجرا کنید تا دلیل را ببینید. |
| `download failed` / `checksum mismatch for …: the download is not the file that was released` | دانلود قطع شده یا دست‌کاری شده. | دوباره امتحان کنید؛ ناهمخوانی مداوم یعنی آینهٔ دست‌کاری‌شده، پس نصبش نکنید. |
| `--from-source needs Go on PATH` / `could not install Go; use --local <path> with a prebuilt binary` / `build failed` / `could not fetch the source` / `could not unpack the source` / `the source archive does not look like this project` | ساخت از سورس. | از ریلیز استفاده کنید، یا `--local` با باینری‌ای که خودتان ساختید. |
| `no such file: …` / `installed binary is not executable` | `--local` به چیزی قابل استفاده اشاره نمی‌کند. | مسیر باینری پنل ساخته‌شده برای همین سرور را بدهید. |
| `could not install PostgreSQL` / `could not initialise PostgreSQL` / `PostgreSQL did not come up; see: journalctl -u postgresql` / `could not create the database role` / `could not create the database` / `could not set the database password` | مرحلهٔ PostgreSQL. | لاگ نام‌برده؛ SQLite یک پرچم فاصله دارد (`--db sqlite`). |
| `service failed to start — see: journalctl -u wui -n 50 --no-pager` | پنل بالا نیامد. | خطوط آخر لاگ یکی از پیام‌های *استارت پنل* در بالاست. |
| `no answer — the terminal closed before the questions were finished` | stdin وسط سؤال تمام شد. | در ترمینال اجرا کنید، یا `-y` و پرچم‌ها را بدهید. |
| `cancelled — nothing was changed` / `nothing was deleted` | شما نه گفتید. | اگر منظورتان بله بود دوباره اجرا کنید. |
| `cannot read randomness from /dev/urandom` | سیستم منبع تصادفی ندارد. | کانتینر خراب است؛ آنجا نصب نکنید. |
| `port 80 is already served by …` + `no terminal to ask for another port — skipping the certificate` | Let's Encrypt پورت ۸۰ می‌خواهد و گرفته است؛ بدون ترمینال، نصب بدون TLS ادامه می‌دهد. | بعدش: `w-ui` ← 20، که پورت جایگزین می‌پرسد. |
| `the install mode is manual or auto, not …` | حالت نصب غلط. | `manual` یا `auto`. |
| `--owner-port is a number from 1 to 65535` / `the owner's port must differ from the panel port (…)` | پورت مالک نامعتبر است، یا همان پورت پنل است. | پورت آزاد دیگر. |
| `… is not a Linux … program; build it for this server (GOARCH=…)` | به `--local` باینری سیستم دیگری داده شده. | برای معماری همین سرور بسازیدش. |
| `Go is still not on PATH after installing it` | ساخت از سورس، و Go قابل استفاده نبود. | یک شل تازه باز کنید و دوباره اجرا کنید، یا ریلیز نصب کنید. |

## `update.sh` {#update-sh}

| پیام | معنی | چه کنید |
|---|---|---|
| `W-UI is not installed on this machine; run install.sh instead` | پنلی برای به‌روزرسانی نیست. | `install.sh` را اجرا کنید. |
| `no release … with a build for … was found` | تگ وجود ندارد، یا برای این معماری باینری ندارد. | نام تگ را چک کنید؛ `dev-latest` برای بیلد چرخشی. |
| `download failed` / `checksum mismatch for …` | دانلود قطع شده یا دست‌کاری شده. | دوباره امتحان کنید. |
| `signature check failed: the download is not a build this project signed` | امضای باینری با کلید پروژه نمی‌خواند. چیزی نصب نشد. | نصبش نکنید. اگر ریلیزهای خودتان را می‌سازید، با کلید خودتان امضا کنید. |
| `the installed panel cannot check signatures; the checksum is what was verified` (warning) | پنل نصب‌شده بدون کلید عمومی ساخته شده. | بی‌ضرر؛ بعد از این به‌روزرسانی، بعدی با امضا چک می‌شود. |
| `the panel did not come back — see: journalctl -u wui -n 50 --no-pager` | پنل تازه بالا نیامد. | پیام‌های *بالا آمدن پنل*. |

## منوی `w-ui` {#the-w-ui-menu}

| پیام | معنی | چه کنید |
|---|---|---|
| `Please install the panel first` / `Panel installed, Please do not reinstall` | گزینه پنل لازم دارد، یا از قبل یکی دارید. | اول نصب کنید، یا گزینهٔ به‌روزرسانی را به کار ببرید. |
| `Please enter the correct number [0-28]` | عدد منو نیست. | عددی از فهرست تایپ کنید. |
| `get current settings error, please check logs` | `wui setting show` شکست خورد؛ دیتابیس باز نشد. | `journalctl -u wui`؛ روی PostgreSQL، روشن است؟ |
| `panel Failed to start, Probably because it takes longer than two seconds to start, Please check the log information later` / `Panel restart failed, …` / `Panel stop failed, …` | وضعیت ظرف دو ثانیه عوض نشد. | لحظه‌ای بعد `w-ui status`؛ بعد لاگ. |
| `w-ui Failed to set Autostart` / `w-ui Failed to cancel autostart` | `systemctl enable/disable` شکست خورد. | فایل یونیت نیست: نصب‌کننده را دوباره اجرا کنید. |
| `Failed to download script, Please check whether the machine can connect Github` / `could not fetch the installer` | GitHub در دسترس نبود. | شبکه تا GitHub. |
| `Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` | اسکریپت به‌روزرسانی یا نصب کامل نرسید. | اتصال را بررسی و تکرار کنید. |
| `The update did not finish; the reason is above.` / `The dev update did not finish; the reason is above.` | به‌روزرسانی شکست خورد؛ چیزی انجام‌شده اعلام نمی‌شود. | علتِ چاپ‌شدهٔ بالای آن را رفع کنید. |
| `Domain name cannot be empty. Please try again.` / `Invalid domain format: …` / `No domain given; cancelled` | دامنهٔ واردشده خالی یا بدشکل است. | دامنه‌ای مثل `vpn.example.com` بنویسید. |
| `Port … is busy; cannot proceed with issuance.` / `Invalid port provided.` | پورت چالش ACME. | پورت آزاد دیگر؛ باید از اینترنت قابل‌دسترس باشد. |
| `Certificate issuance failed, script exiting...` / `Issuing certificate failed, please check logs` / `Failed to issue certificate for IP: …` / `IP certificate setup failed.` | Let's Encrypt رد کرد یا به سرور نرسید. | پورت ۸۰ (یا آنچه دادید) از اینترنت باز؛ DNS به این‌جا؛ rate-limit نشده (۵ در هفته برای هر نام). لاگ acme.sh در `/root/.acme.sh/`. |
| `Certificate installation failed, script exiting...` / `Installing certificate failed, exiting.` / `Certificate files not found after installation` / `Error: Certificate or private key file not found for …` | فایل‌ها در `/etc/wui/certs/<name>/` ننشستند. | مجوزها؛ گزینه را دوباره اجرا کنید. |
| `Failed to install acme.sh` / `Install acme failed, please check logs.` / `Installation of acme.sh failed.` / `install socat failed, please check logs` | acme.sh یا socat نصب نشد. | شبکه؛ `curl https://get.acme.sh` را دستی اجرا کنید. |
| `Auto renew failed, certificate details:` / `Auto update setup failed, script exiting...` | hook تمدید یا آپگرید acme.sh. | جزئیات چاپ‌شده زیرش. |
| `Backup failed: …` / `backup failed: …` / `Restore failed: …` / `restore failed: …` | از `wui backup`؛ متن بعد از دونقطه پیام خود پنل است که زیر *بکاپ و بازگردانی* آمده. | پیام بعد از دونقطه را در [بکاپ و بازگردانی](#backup-and-restore) بخوانید. |
| `The panel did not come back; see: journalctl -u … -n 50` | بعد از بازگردانی. | لاگ؛ وضعیت قبلی نگه داشته شده. |
| `the backup does not check out, so nothing was moved: …` / `restore failed, so nothing was moved: …` | جابه‌جایی بین موتورها، پیش از هر تغییری. | متن بعد از دونقطه؛ پنل همان‌طور که بود مانده. |
| `the panel could not load the data into …` / `the panel stopped while loading the data into …` | جابه‌جایی بین موتورها. پنل خودکار به موتور و داده‌ی قبلی‌اش برگردانده شده. | خطوطی که زیرش چاپ شده و `journalctl -u wui`. |
| `the panel has not finished loading after 30 minutes; it is left running on …` | جابه‌جایی پنلی خیلی بزرگ، یا سرور دیتابیسی که بیش از حد کند است. | `journalctl -u wui`؛ خط بعدی می‌گوید چطور برگردید. |
| `PostgreSQL is not installed` / `PostgreSQL is not set up for the panel yet; choose 1 first` / `PostgreSQL install failed` | مرحلهٔ PostgreSQL نیست یا شکست خورده. | اول گزینهٔ 25 ← 1. |
| `No such file` | مسیر بازگردانی وجود ندارد. | مسیر را بررسی کنید. |
| `ERROR: You must be root to run this script!` | منو root می‌خواهد. | `sudo w-ui`. |
