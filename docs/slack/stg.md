# stg コマンド

## Summary

`stg` コマンドは、使わない期間の Dreamkast の stg 環境を縮退（sleep）させ、必要なときに復帰（wake）させるためのコマンドです。データ（RDS・S3）はそのまま残ります。

実処理は [cloudnativedaysjp/dreamkast-infra](https://github.com/cloudnativedaysjp/dreamkast-infra) の `stg-sleep.yml` が行い、seaman はそれを workflow_dispatch で起動するだけです。詳細は dreamkast-infra の README の「stg の縮退（sleep）と復帰（wake）」を確認してください。

## Usage

- `@seaman stg sleep`: 確認ボタンを押すと縮退します。ECS のタスクを 0 にし、RDS を停止します
- `@seaman stg wake`: 確認ボタンを押すと復帰します。RDS を起動し、接続できるようになってから ECS のタスクを戻します（10 分ほどかかります）
- `@seaman stg status`: 縮退中か稼働中かを表示します（dreamkast-infra の `ecspresso/stg/sleep.json` の値）

## Configuration

```yaml
stg:
  enabled: true
  # 以下は省略したときの値
  repository: cloudnativedaysjp/dreamkast-infra
  workflow: stg-sleep.yml
  ref: main
  sleepFile: ecspresso/stg/sleep.json
  # コマンドを受け付けるチャンネル ID。空ならどのチャンネルでも受け付ける
  allowedChannels: []
```

`github.accessToken` のトークンに、`repository` のワークフローを起動する権限（fine-grained token なら Actions: Read and write と Contents: Read）が必要です。
