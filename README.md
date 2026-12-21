# Appleseum Store
[README на русском](README_RU.md) · [Apache License 2.0](LICENSE)

🏛️ Curated catalog of iOS/iPadOS apps in portable Appleseum format. No jailbreak, periodic re-signing, or reinstallation required — install an app once and keep using it.

## Contents

1. [What is Appleseum Store](#1-what-is-appleseum-store)
2. [How to use](#2-usage)
3. [FAQ](#3-faq)
4. [Contributing](#4-contributing)

## <a name="1-what-is-appleseum-store" /> [1.](#1-what-is-appleseum-store) What is Appleseum Store
Appleseum Store is a curated catalog of iOS/iPadOS apps maintained by the developers of [Appleseum](https://github.com/hyperion-cs/appleseum). The catalog focuses mainly on apps that are no longer available in the App Store.

What this gives you:
- **Works without purchase history:** install apps on your iPhone/iPad even if you never downloaded them on your Apple account before;
- **Original App Store apps:** the catalog includes only genuine App Store apps — after installation, they work as usual and do not expire over time;
- **No third-party data:** before publication, every file is cleaned of personal details and account binding.

> [!WARNING]
> Appleseum Store is not an official Apple service. Use it at your own risk; the authors and maintainers accept no responsibility for any problems, and third-party app behavior remains the responsibility of each app's developer.

![Appleseum Store](static/images/store_ru.png)

## <a name="2-usage" /> [2.](#2-usage) How to use
Appleseum Store works through [Appleseum](https://github.com/hyperion-cs/appleseum). If you have not set up the utility yet, start with the [Appleseum README](https://github.com/hyperion-cs/appleseum/blob/main/README.md).

The installation flow is the same as [downloading apps from the App Store catalog](https://github.com/hyperion-cs/appleseum#4-usage): switch the catalog source to **Appleseum Store**, choose the apps you want, download them to your library, and install them on your iPhone/iPad.

## <a name="3-faq" /> [3.](#3-faq) FAQ
#### <a name="3.1-submit-app" /> [3.1.](#3.1-submit-app) How can I add an app to the store?
User submissions help expand the catalog with delisted apps and missing versions. Maintainers review and publish all submissions manually.

**Which apps are accepted:**
- **Original App Store release:** the app must come from the App Store (mostly from your "purchase" history);
- **Prepared in Appleseum:** export the file from Appleseum in **"Portable"** mode so the utility removes your personal data from it and unbinds the app from the account;
- **Up to 2 GB:** maximum file size allowed by GitHub Releases;
- **Not yet in the catalog:** check that this app/version is not already published (older versions are also accepted — e.g., if they support earlier iOS/iPadOS versions or offer advantages over newer builds).

**Preparing files in Appleseum:**
1. Download the apps in Appleseum (or add existing `.ipa` files in **"Downloads"** and unbind them from their source account in **"Details"** if needed);
2. Open **"Details"** for each app and check all three statuses:
   - **Apple code signature:** `Signed by Apple App Store`
   - **Account binding:** `Unbound — ready to link to any account` (or `No FairPlay DRM (account binding not needed)`)
   - **File privacy:** `De-identified — safe to share`
3. In **"Downloads"**, select one or more apps, open **"More" => "Export .ipa"**, choose **"Portable"**, and click **"Download"** to save the files;
4. Upload the saved files (individually or in a shared folder) to a file host accessible by direct link without registration or a password (e.g., Google Drive, Yandex Disk, Dropbox, MEGA, etc.).

**Submitting a request:**
1. Open the [app submission form](https://github.com/hyperion-cs/appleseum-store/issues/new?template=01-submit-app-en.yml);
2. List the apps one per line: name, version (if known), and the original app's real name if the app uses a disguised name (e.g., `Notebook — 1.0.3 (original: Horizon)`) — all other details are read directly from the `.ipa` files;
3. Paste the download links in the same order, or a single link to a shared folder;
4. Specify whether post-install activation is required (write "No" or provide instructions — deep link, passcode, etc.);
5. Confirm all three checklist items and optionally note where the app is delisted from the App Store (as far as you know) or add a comment.

You can submit either one app or several in a single issue. Maintainers verify each file before publishing; if some files fail verification or are already in the catalog, the remaining ones will still be added. Once the apps appear in the catalog or the issue is closed, you can delete the temporary files from the file host.

#### <a name="3.2-safety" /> [3.2.](#3.2-safety) Is it safe to install apps from Appleseum Store?
Yes, apps come as unmodified App Store originals that iOS/iPadOS itself verifies during installation and launch. Technically, every `.ipa` preserves its original Apple App Store code signature (`Apple Root CA` and an intact `CodeDirectory`). Maintainers also check package integrity and de-identification before publishing, while third-party app behavior remains the responsibility of each app's developer.

#### <a name="3.3-purchase-history" /> [3.3.](#3.3-purchase-history) Does the app need to be in my Apple account's purchase history?
No. Files in Appleseum Store are stored in portable format: the original owner's [FairPlay](https://en.wikipedia.org/wiki/FairPlay) DRM binding is removed.

#### <a name="3.4-file-host" /> [3.4.](#3.4-file-host) Why do I need a file host to submit an app?
GitHub Issues do not support attaching `.ipa` files or large binary archives. Sharing a temporary download link lets maintainers fetch, verify, and publish the file.

#### <a name="3.5-report-issue" /> [3.5.](#3.5-report-issue) How do I report a broken app or catalog error?
Open an [issue](https://github.com/hyperion-cs/appleseum-store/issues) with the app name, `Bundle ID`, version, and a short description of the problem (e.g., a broken build, wrong group assignment, missing search alias, etc.).

## <a name="4-contributing" /> [4.](#4-contributing) Contributing
You can greatly help grow Appleseum Store by [submitting apps](#3.1-submit-app), reporting catalog issues, or starring the repository. For bugs and feature requests related to the Appleseum utility itself, use the [Appleseum repository](https://github.com/hyperion-cs/appleseum/issues).

Rights to third-party `.ipa` applications remain with their respective copyright holders.
