---
description: "Müşteriler üzerindeki etiketler (bayi, bölge, plan veya parti gibi): müşteri listesini süzmek ve bir etiketi taşıyan herkes üzerinde tek seferde işlem yapmak için."
---

# Gruplar {#groups}

Bu sayfa **Gruplar**'ı anlatır: grubun ne olduğu, sayfadaki sayılar ve tablo, grup menüsündeki her öğe, grupların Müşteriler sayfasında nasıl göründüğü, bayi gruplarının nasıl ayrı tutulduğu ve API.

Grup, müşteriler üzerindeki bir etikettir: bir bayinin partisi, bir bölge, bir plan kademesi, bir deneme. Müşteri listesini süzmek ve etiketi taşıyan herkes üzerinde tek seferde işlem yapmak için kullanın: süre uzatın, trafik ekleyin, sıfırlayın, açın veya kapatın.

Grup yalnızca bir ad ve bir not tutar. Üyelerine kendi planını vermez; gruba konan müşteri kendi kotasını, bitiş tarihini ve kullanıcılarını korur.

Bir müşteri **birkaç grupta** olabilir (örneğin bir bayinin, bir bölgenin ve bir plan kademesinin), bu yüzden grupların sayıları müşteri sayısından fazla edebilir.

::: tip Örnek
40 kişiye bir yaz kampanyası sattınız. Hepsini `summer` adlı bir gruba koyun. Ağustosta grubun menüsünü açıp 7 günle **Geçerliliği uzat**'ı seçin: 40'ı da kendi bitiş tarihinden sayılarak bir hafta fazla alır.
:::

## Adım adım grup oluşturup doldurma {#create-a-group-and-fill-it-step-by-step}

1. **Grup ekle**'ye basın, **Grup** adını ve isterseniz bir **Not** yazıp kaydedin.
1. Grubun ☰ menüsünü açıp **Gruba müşteri ekle**'yi seçin.
1. Arayın, müşterileri işaretleyin ve **Kaydet**'e basın.

Müşteriler sayfasından da yapabilirsiniz: müşterileri işaretleyip **daha fazla → Gruba ekle**'yi seçin ya da bir müşterinin **Gruplar** kutusuna doğrudan yeni bir grup adı yazın.

::: tip Ad kuralları
Grup adının başındaki ve sonundaki boşluklar kırpılır ve en fazla **64 karakter** olur. Adlar **büyük/küçük harfe bakılmadan** eşleştirilir; `Trial` ile `trial` aynı gruptur ve ilk kullandığınız yazım saklanır. Yalnızca harf büyüklüğü farklı ikinci bir grup oluşturursanız panel reddeder: *a group called "trial" already exists*. Sınırı aşan ad *group names are limited to 64 characters* ile reddedilir.
:::

## Adım adım bir partiyi uzatma veya doldurma {#extend-or-top-up-a-batch-step-by-step}

1. Grubun ☰ menüsünü açın.
1. Daha fazla süre için **Geçerliliği uzat**'ı seçin, **Eklenecek gün** alanına bir sayı yazıp kaydedin. Süresi kalan her üye onu korur; tarihi geçmiş olanlar bugünden sayılır ve yeniden açılır.
1. Daha fazla veri için **Kotayı ayarla**'yı seçin, GB sayısını yazıp (sınırsız için boş bırakın) kaydedin. Verisi bitmiş olup artık yeri olan herkes yeniden açılır.
1. Kotaya dokunmadan ayı baştan başlatmak için **Kullanımı sıfırla**'yı seçin: her üyenin sayacı sıfıra döner.

Her işlem kaç müşteriyi değiştirdiğini bildirir (*Uygulandı — N*). Üyelere etki eden işlemler, grupta kimse yokken gri görünür.

## Üst şerit {#the-strip}

| Sayı | Ne olduğu |
|--------|------------|
| **Gruplar** | Kaç grup olduğu. |
| **Gruplanmış müşteriler** | En az bir grupta olan müşteri sayısı. |
| **Yükleme / İndirme** | Gruplanmış müşterilerin gönderdiği ve aldığı. |
| **Trafik** | İkisinin toplamı. |

## Tablo {#the-table}

**Grup ekle**, bir **Grup** adı ve isteğe bağlı bir **Not** ile boş bir grup oluşturur. Grup, içinde kimse olmadan da var olabilir.

| Sütun | Ne gösterir |
|--------|---------------|
| **İşlemler** | ☰ grubun menüsünü açar; ✎ adını değiştirir. |
| **Grup** | Ad. Müşteriler sayfasını bu gruba süzülmüş olarak açmak için tıklayın. |
| **Müşteriler** | Kaç müşterinin bu etiketi taşıdığı. |
| **Yükleme** / **İndirme** | Üyelerinin gönderdiği ve aldığı. |
| **Kullanılan trafik** | İkisinin toplamı. |

## Grup menüsü {#the-group-menu}

Üyelere etki eden öğeler grup boşken gri görünür. Çizginin altındaki öğeler geri alınamaz.

| Öğe | Ne yapar |
|------|--------------|
| **Geçerliliği uzat** | Her üyenin kendi bitiş tarihine **Eklenecek gün** kadar ekler; süresi kalan herkes onu korur. Tarihi geçmiş olanlar bugünden sayılır ve yeniden açılır. Bitiş tarihi olmayan üyeler (süresi hiç dolmayan veya ilk bağlantısını bekleyen planlar) olduğu gibi kalır. Negatif sayı gün eksiltir. |
| **Kotayı ayarla** | Her üyeye GB olarak aynı kotayı verir; boş, sınırsız demektir. Verisi bitmiş olup artık yeri olan herkes yeniden açılır. |
| **Kullanımı sıfırla** | Her üyenin kullanılan trafiğini sıfırlar. Verisi bitmiş herkes yeniden açılır. |
| **Etkinleştir** / **Devre dışı bırak** | Her üyeyi açar veya kapatır. Biten bir plan bir tur içinde yeniden kesilir: anahtar değil, daha fazla trafik veya süre gerekir. |
| **Gruba müşteri ekle** | Grupta olmayan müşterilerin aramalı listesi. İşaretleyip **Kaydet**. |
| **Grubu yeniden adlandır** | **Yeni ad** ister. Zaten var olan bir gruba yeniden adlandırmak ikisini birleştirir. |
| **Müşterileri çıkar** | Üyelerin aramalı listesi. İşaretleyip **Kaydet**. Yalnızca bu gruptan çıkarlar, diğerleri kalır. |
| **Grubu dağıt** | Herkesi gruptan çıkarır ve boş bırakır. Müşteriler korunur. |
| **Tüm müşterileri sil** | Gruptaki her müşteriyi tüm dosyalarıyla siler. Yalnızca etiketi değil, kişileri siler. |
| **Grubu sil** | Grubu kaldırır. Müşterileri korunur ve yalnızca bu etiketi yitirir. |

Çizginin altındaki üç öğe önce onay ister; böylece imlecin kayması silmeye değil ayırıcıya denk gelir:

- **Müşterileri çıkar** ve **Grubu dağıt**, *Herkes gruptan çıkarılır ve grup boşaltılır* ile onay ister; müşteriler korunduğu için geri alınabilir.
- **Tüm müşterileri sil**, **Bu gruptaki tüm müşteriler silinsin mi?** penceresini açar ve etiket değil para ödeyen müşterileri sildiği için düğme açılmadan önce **grubun adını yazmanızı** ister. Yapılandırmalarını ve kullanımlarını sildiğini ve geri alınamayacağını bildirir.
- **Grubu sil**, *Grup kaldırılır. İçindeki müşteriler kaldırılmaz* ile onay ister ve kaç müşterinin gruptan çıkarıldığını bildirir.

::: danger Tüm müşterileri sil kişileri siler
**Tüm müşterileri sil** gruptaki her müşteriyi ve sahip oldukları her dosyayı siler ve geri alınamaz. Yalnızca etiketi kaldırmak için **Grubu sil** veya **Grubu dağıt** kullanın.
:::

## Müşteriler sayfasında gruplar {#groups-on-the-clients-page}

- **Gruplar** sütunu müşterinin ilk grubunu ve gerisi için *+N* gösterir. Listeyi ona göre süzmek için birine tıklayın.
- Müşteri formundaki **Gruplar** kutusu bir seçicidir. Var olan grupları seçin ya da yeni bir ad yazıp Enter'a basın veya *Add "name"* seçeneğini seçip oracıkta başlatın. Etiketin üzerindeki × müşteriyi yalnızca o gruptan çıkarır.
- **daha fazla → Gruba ekle** ve **daha fazla → Gruptan çıkar** seçili müşterilere uygulanır. Süzgeç panelindeki **Gruplar** listeyi seçilen gruplardan herhangi birine daraltır.

## Bayiler {#resellers}

Bir [bayinin](/tr/panel/operators) kendi grupları vardır. Adlar operatör başına benzersizdir; iki bayi birbirinin grubunu görmeden ayrı birer "trial" grubuna sahip olabilir.

Bir bayinin oluşturduğu her müşteri, sahibin o bayi için adlandırdığı gruba da konur. Bayi o grubu hiç görmez ve adını değiştiremez, silemez veya müşteri çıkaramaz; bu yüzden ona göre süzmek sahibe bunların kimin müşterileri olduğunu söyler.

## API'den {#from-the-api}

Müşteri `groups` adlı bir liste taşır. Eski `group` alanı hâlâ çalışır ve tek öğeli liste demektir. `POST /api/groups/assign` `{group, ids, remove}` alır.
