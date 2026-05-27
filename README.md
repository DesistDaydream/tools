# cloud-whitelist — 公有云安全组白名单工具

自动获取本机公网 IP，批量向阿里云所有区域的安全组添加入方向放行规则。

## 依赖

- Go 1.22+
- GCC（Fyne 需要 CGO）：Windows 上安装 [TDM-GCC](https://jmeubank.github.io/tdm-gcc/)

## 构建（在 Windows 上执行）

```powershell
go mod tidy
go build -ldflags="-H windowsgui" -o bin/cloud-whitelist.exe ./cmd
```

`-H windowsgui` 让程序以纯 GUI 方式启动，不弹黑色控制台窗口。

## 使用说明

1. 下拉框选择云厂商（当前支持阿里云）
2. 输入 Access Key ID / Access Key Secret
   - **强烈建议**使用只有最小权限的 RAM 子账号 AK（见下方权限策略）
3. 填写规则描述，如 `home-2025-06`
4. 点击"确定"

程序会：
1. 查询本机公网 IP（通过 ipify / icanhazip 等公共接口）
2. 遍历 22 个常用区域的所有安全组（默认只有北京）
3. 为每个安全组添加该 IP 的 TCP 全端口（1-65535）入方向放行规则
4. 未开通的区域自动跳过

## 阿里云 RAM 最小权限策略

```json
{
  "Version": "1",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "ecs:DescribeSecurityGroups",
        "ecs:AuthorizeSecurityGroup"
      ],
      "Resource": "*"
    }
  ]
}
```

## 扩展其他云厂商

实现 `internal/cloud/provider.go` 中的 `Provider` 接口，
在 `cmd/main.go` 的 `providers` 切片注册，GUI 下拉框自动出现。

## 使用的 SDK

| 云厂商 | SDK |
|--------|-----|
| 阿里云 | [alibabacloud-go/ecs-20140526](https://github.com/alibabacloud-go/ecs-20140526)（官方现行维护版本） |

> 注：旧版 `aliyun/alibaba-cloud-sdk-go` 已于 2026-02-11 归档，本项目使用新版模块化 SDK。
