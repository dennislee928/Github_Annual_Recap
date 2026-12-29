# Marketplace action 與 Instagram 直連評估（2026-12-29）

## GitHub Marketplace action：可行

[官方發佈規定](https://docs.github.com/en/enterprise-cloud@latest/actions/how-tos/create-and-publish-actions/publish-in-github-marketplace)（發佈前再核對一次）：

- repo 公開，根目錄有一個 action metadata 檔（`action.yml`）。
- repo 不可包含 workflow 檔。本 repo 有 `.github/workflows/recap.yml`，所以需另開 repo（例如 `github-recap-action`）。
- action 名稱需唯一，不可與既有 action、分類、使用者或組織重名。

做法：composite action。inputs 為 `token`、`user`、`year`、`timezone`、`include-private`、`video`；步驟沿用 `recap.yml`；輸出 artifact 路徑。打 release 時勾選發佈到 Marketplace。

注意事項：

- 使用者必須自備 PAT。內建 `GITHUB_TOKEN` 讀不到私有與 org 貢獻。
- 公開 repo 的 artifact 可被任何登入者下載，`include-private` 必須預設關閉。
- `web/assets/icons/` 的 Octocat 與 GitHub logo 屬 GitHub 商標素材。對外散佈前請依 GitHub logo 使用規範確認，或換成自繪圖示。

## Instagram 直連：有條件可行，本輪未實作

依 [IG User Media 參考](https://developers.facebook.com/docs/instagram-platform/instagram-graph-api/reference/ig-user/media/) 與第三方整理：

- 帳號需為 Business 或 Creator，個人帳號不能用 API 發佈（第三方來源）。
- 限時動態：`media_type=STORIES`；圖片用 `image_url`（JPEG、≤8 MB），影片用 `video_url`（MP4）。
- 媒體需放在 Meta 抓得到的公開 URL。Actions artifact 需要登入，不能直接用；需另放 GitHub Pages、release asset 或物件儲存。
- 流程：建立 container → 等狀態 `FINISHED` → `media_publish`。24 小時上限 100 則。
- 長效 token 會過期，需定期更新。
- 幫他人帳號發佈預期需要 Meta App Review；尚未查到官方確認。
- API 不支援連結、投票、地點貼圖（第三方來源）。

建議：之後做成獨立的手動 workflow，預設關閉，發佈前先人工看過影片。在那之前，下載 `recap.mp4` 用手機上傳即可。
