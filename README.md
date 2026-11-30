# Proxy Rules

按分流用途整理并发布多种格式的代理规则集，同时提供只包含指定分类的 `geosite.dat`。

同一份分类规则会被同时转换为 Clash 使用的 `.txt`（Rule Provider）、`.mrs`，以及 sing-box 使用的 `.srs`（sing-box rule-set），便于在同一份数据上运行不同客户端。

## 发布产物

| 分类 | 规则类型 | Clash 文本 | Clash MRS | sing-box SRS |
| --- | --- | --- | --- | --- |
| `apple` | 域名 | [apple.txt][txt-apple] | [apple.mrs][mrs-apple] | [apple.srs][srs-apple] |
| `applications` | 进程名（classical） | [applications.txt][txt-applications] | — | [applications.srs][srs-applications] |
| `cncidr` | IP-CIDR | [cncidr.txt][txt-cncidr] | [cncidr.mrs][mrs-cncidr] | [cncidr.srs][srs-cncidr] |
| `direct` | 域名 | [direct.txt][txt-direct] | [direct.mrs][mrs-direct] | [direct.srs][srs-direct] |
| `gfw` | 域名 | [gfw.txt][txt-gfw] | [gfw.mrs][mrs-gfw] | [gfw.srs][srs-gfw] |
| `google` | 域名 | [google.txt][txt-google] | [google.mrs][mrs-google] | [google.srs][srs-google] |
| `greatfire` | 域名 | [greatfire.txt][txt-greatfire] | [greatfire.mrs][mrs-greatfire] | [greatfire.srs][srs-greatfire] |
| `icloud` | 域名 | [icloud.txt][txt-icloud] | [icloud.mrs][mrs-icloud] | [icloud.srs][srs-icloud] |
| `lancidr` | IP-CIDR | [lancidr.txt][txt-lancidr] | [lancidr.mrs][mrs-lancidr] | [lancidr.srs][srs-lancidr] |
| `private` | 域名 | [private.txt][txt-private] | [private.mrs][mrs-private] | [private.srs][srs-private] |
| `proxy` | 域名 | [proxy.txt][txt-proxy] | [proxy.mrs][mrs-proxy] | [proxy.srs][srs-proxy] |
| `reject` | 域名 | [reject.txt][txt-reject] | [reject.mrs][mrs-reject] | [reject.srs][srs-reject] |
| `telegramcidr` | IP-CIDR | [telegramcidr.txt][txt-telegramcidr] | [telegramcidr.mrs][mrs-telegramcidr] | [telegramcidr.srs][srs-telegramcidr] |
| `tld-not-cn` | 域名 | [tld-not-cn.txt][txt-tld] | [tld-not-cn.mrs][mrs-tld] | [tld-not-cn.srs][srs-tld] |

`applications` 是包含 `PROCESS-NAME` 的 classical 规则：Clash 侧只能以 `behavior: classical` 的文本规则集使用（MRS 不支持进程匹配），sing-box 侧则会生成包含 `process_name` 的 `.srs`。

上表之外，`--exportlists` 中使用的原始分类名也会保留一份文件，因此还会同时看到 `tld-!cn.txt`、`tld-!cn.mrs`、`tld-!cn.srs`。

除分类文件外还会发布：

- [geosite.dat][geosite] 及其 [SHA-256][geosite-sha]
- [gfwlist.txt][gfwlist]（Base64 编码的 AutoProxy 格式）
- [mrs.sha256sum][mrs-sha]、[srs.sha256sum][srs-sha]、[rules.sha256sum][rules-sha]
- [全部发布文件][releases]

全部产物同时推送到仓库的 `release` 分支，可直接用 `https://raw.githubusercontent.com/irorikon/proxy-rules/release/<文件名>` 引用。

`geosite.dat` 按以下属性过滤：

- `cn`：排除 `@!cn` 和 `@ads`
- `geolocation-cn`：排除 `@!cn` 和 `@ads`
- `geolocation-!cn`：排除 `@cn` 和 `@ads`

## 使用示例

### sing-box

`*.srs` 为 sing-box rule-set 二进制格式（`format: binary`），使用 sing-box 官方 `common/srs` 写出，版本为 1，可被 1.8 及以上版本加载。

```json
{
  "route": {
    "rule_set": [
      {
        "type": "remote",
        "tag": "proxy",
        "format": "binary",
        "url": "https://github.com/irorikon/proxy-rules/releases/latest/download/proxy.srs",
        "update_interval": "1d"
      },
      {
        "type": "remote",
        "tag": "reject",
        "format": "binary",
        "url": "https://github.com/irorikon/proxy-rules/releases/latest/download/reject.srs",
        "update_interval": "1d"
      },
      {
        "type": "remote",
        "tag": "applications",
        "format": "binary",
        "url": "https://github.com/irorikon/proxy-rules/releases/latest/download/applications.srs",
        "update_interval": "1d"
      }
    ],
    "rules": [
      { "rule_set": "applications", "action": "route", "outbound": "proxy" },
      { "rule_set": "reject", "action": "reject" },
      { "rule_set": "proxy", "action": "route", "outbound": "proxy" }
    ]
  }
}
```

说明：

- `rule_set` 自 sing-box 1.8.0 起可用；`format` 在 `url`/`path` 以 `.srs` 结尾时可省略，此处显式写出更清晰。
- 域名分类在 SRS 中同时提供 `domain`（精确匹配）与 `domain_suffix`（后缀匹配），`domain_keyword`、`domain_regex` 规则也会一并写入，sing-box 侧不会丢失规则。
- `*cidr` 分类写入 `ip_cidr`；如需匹配源地址，在路由规则上添加 `"rule_set_ip_cidr_match_source": true`（1.10.0 起；1.8/1.9 写作 `rule_set_ipcidr_match_source`）。
- `applications.srs` 写入 `process_name`，仅在 Linux、Windows 和 macOS 上生效。
- `action` 自 1.11.0 起可用。更低版本请去掉 `action`，直接写 `"outbound": "proxy"`；`reject` 请改为 `"outbound": "block"`。

### Clash

```yaml
rule-providers:
  proxy:
    type: http
    behavior: domain
    format: mrs
    url: https://github.com/irorikon/proxy-rules/releases/latest/download/proxy.mrs
    path: ./ruleset/proxy.mrs
    interval: 86400

rules:
  - RULE-SET,proxy,PROXY
```

CIDR 分类使用 `behavior: ipcidr`。`applications` 为 classical 规则，只能用文本形式加载：

```yaml
rule-providers:
  applications:
    type: http
    behavior: classical
    format: yaml
    url: https://github.com/irorikon/proxy-rules/releases/latest/download/applications.txt
    path: ./ruleset/applications.yaml
    interval: 86400
```

## 本地构建

需要 Go、Bash、curl、awk（Windows 可使用 Git for Windows 自带的 Bash）。

1. 生成 `geosite.dat` 与指定分类的文本 / MRS / SRS：

```sh
go run ./ \
  --datapath=./domain-list-community/data \
  --outputpath=./publish \
  --exportlists=icloud,private,tld-!cn
```

2. 拉取上游数据并整理全部分类：

```sh
bash ./.github/scripts/generate-rules.sh ./publish
```

脚本会下载上游规则源，按分类归一化为 `<分类>.rules`，写出 Clash 文本规则集，并调用 `go run ./ --mrsrulespath=... --srsrulespath=...` 生成 `.mrs` 与 `.srs`。

### 命令行参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--datapath` | `./data` | 域名列表数据目录，每个文件为一个分类 |
| `--datname` | `geosite.dat` | 生成的 dat 文件名 |
| `--outputpath` | `./publish` | 输出目录 |
| `--exportlists` | 见源码 | 需要导出为文本 / MRS / SRS 的分类，逗号分隔 |
| `--excludeattrs` | `cn@!cn@ads,geolocation-cn@!cn@ads,geolocation-!cn@cn@ads` | `geosite.dat` 中按分类排除的属性 |
| `--togfwlist` | `geolocation-!cn` | 导出为 GFWList 的分类 |
| `--mrsrulespath` | 空 | 已归一化的 `<分类>.rules` 目录，转换出 Clash MRS 后退出 |
| `--srsrulespath` | 空 | 已归一化的 `<分类>.rules` 目录，转换出 sing-box SRS 后退出 |

`--mrsrulespath` 与 `--srsrulespath` 可同时指定，会在同一次运行中输出两种格式；两者都为空时执行完整构建。

### 分类规则文件格式

`<分类>.rules` 每行一条规则。生成 `.mrs` 时忽略无法表达的规则，生成 `.srs` 时按下列约定解析：

| 分类类型 | 行格式 | 转换结果 |
| --- | --- | --- |
| 域名 | `example.com` | `domain`（MRS 中为精确匹配） |
| 域名 | `+.example.com` | `domain_suffix`（MRS 中为后缀匹配） |
| IP-CIDR | `10.0.0.0/8` | `ip_cidr` |
| classical | `PROCESS-NAME,frpc` | `process_name` |

## 外部资源声明

构建过程依赖以下外部资源，仅作为数据来源与依赖库使用，本项目不镜像也不重新分发它们的内容：

**数据来源**

- [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community)：生成 `geosite.dat` 及 `icloud`、`private`、`tld-not-cn` 分类的域名数据。
- [Loyalsoldier/v2ray-rules-dat](https://github.com/Loyalsoldier/v2ray-rules-dat)：`direct`、`proxy`、`reject`、`gfw`、`greatfire` 分类的域名来源。
- [Loyalsoldier/geoip](https://github.com/Loyalsoldier/geoip)：`cncidr`、`lancidr`、`telegramcidr` 的 IP 段来源。
- [Loyalsoldier/clash-rules](https://github.com/Loyalsoldier/clash-rules)：`applications` 的进程名来源。
- [felixonmars/dnsmasq-china-list](https://github.com/felixonmars/dnsmasq-china-list)：`apple`、`google` 分类的域名来源。

**依赖库**

- [SagerNet/sing-box](https://github.com/SagerNet/sing-box)：`common/srs` 与 `option`，用于写出并校验 sing-box rule-set（SRS）。
- [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo)：MRS 读写实现，用于生成并校验 Clash MRS。
- [v2fly/v2ray-core](https://github.com/v2fly/v2ray-core)：`routercommon` 中的 `GeoSite` 结构，用于写出 `geosite.dat`。

## 许可

本项目以 [MIT](LICENSE) 许可证发布，`LICENSE` 中保留了上游项目的原始版权声明。


[txt-apple]: https://github.com/irorikon/proxy-rules/releases/latest/download/apple.txt
[mrs-apple]: https://github.com/irorikon/proxy-rules/releases/latest/download/apple.mrs
[srs-apple]: https://github.com/irorikon/proxy-rules/releases/latest/download/apple.srs
[txt-applications]: https://github.com/irorikon/proxy-rules/releases/latest/download/applications.txt
[srs-applications]: https://github.com/irorikon/proxy-rules/releases/latest/download/applications.srs
[txt-cncidr]: https://github.com/irorikon/proxy-rules/releases/latest/download/cncidr.txt
[mrs-cncidr]: https://github.com/irorikon/proxy-rules/releases/latest/download/cncidr.mrs
[srs-cncidr]: https://github.com/irorikon/proxy-rules/releases/latest/download/cncidr.srs
[txt-direct]: https://github.com/irorikon/proxy-rules/releases/latest/download/direct.txt
[mrs-direct]: https://github.com/irorikon/proxy-rules/releases/latest/download/direct.mrs
[srs-direct]: https://github.com/irorikon/proxy-rules/releases/latest/download/direct.srs
[txt-gfw]: https://github.com/irorikon/proxy-rules/releases/latest/download/gfw.txt
[mrs-gfw]: https://github.com/irorikon/proxy-rules/releases/latest/download/gfw.mrs
[srs-gfw]: https://github.com/irorikon/proxy-rules/releases/latest/download/gfw.srs
[txt-google]: https://github.com/irorikon/proxy-rules/releases/latest/download/google.txt
[mrs-google]: https://github.com/irorikon/proxy-rules/releases/latest/download/google.mrs
[srs-google]: https://github.com/irorikon/proxy-rules/releases/latest/download/google.srs
[txt-greatfire]: https://github.com/irorikon/proxy-rules/releases/latest/download/greatfire.txt
[mrs-greatfire]: https://github.com/irorikon/proxy-rules/releases/latest/download/greatfire.mrs
[srs-greatfire]: https://github.com/irorikon/proxy-rules/releases/latest/download/greatfire.srs
[txt-icloud]: https://github.com/irorikon/proxy-rules/releases/latest/download/icloud.txt
[mrs-icloud]: https://github.com/irorikon/proxy-rules/releases/latest/download/icloud.mrs
[srs-icloud]: https://github.com/irorikon/proxy-rules/releases/latest/download/icloud.srs
[txt-lancidr]: https://github.com/irorikon/proxy-rules/releases/latest/download/lancidr.txt
[mrs-lancidr]: https://github.com/irorikon/proxy-rules/releases/latest/download/lancidr.mrs
[srs-lancidr]: https://github.com/irorikon/proxy-rules/releases/latest/download/lancidr.srs
[txt-private]: https://github.com/irorikon/proxy-rules/releases/latest/download/private.txt
[mrs-private]: https://github.com/irorikon/proxy-rules/releases/latest/download/private.mrs
[srs-private]: https://github.com/irorikon/proxy-rules/releases/latest/download/private.srs
[txt-proxy]: https://github.com/irorikon/proxy-rules/releases/latest/download/proxy.txt
[mrs-proxy]: https://github.com/irorikon/proxy-rules/releases/latest/download/proxy.mrs
[srs-proxy]: https://github.com/irorikon/proxy-rules/releases/latest/download/proxy.srs
[txt-reject]: https://github.com/irorikon/proxy-rules/releases/latest/download/reject.txt
[mrs-reject]: https://github.com/irorikon/proxy-rules/releases/latest/download/reject.mrs
[srs-reject]: https://github.com/irorikon/proxy-rules/releases/latest/download/reject.srs
[txt-telegramcidr]: https://github.com/irorikon/proxy-rules/releases/latest/download/telegramcidr.txt
[mrs-telegramcidr]: https://github.com/irorikon/proxy-rules/releases/latest/download/telegramcidr.mrs
[srs-telegramcidr]: https://github.com/irorikon/proxy-rules/releases/latest/download/telegramcidr.srs
[txt-tld]: https://github.com/irorikon/proxy-rules/releases/latest/download/tld-not-cn.txt
[mrs-tld]: https://github.com/irorikon/proxy-rules/releases/latest/download/tld-not-cn.mrs
[srs-tld]: https://github.com/irorikon/proxy-rules/releases/latest/download/tld-not-cn.srs
[geosite]: https://github.com/irorikon/proxy-rules/releases/latest/download/geosite.dat
[geosite-sha]: https://github.com/irorikon/proxy-rules/releases/latest/download/geosite.dat.sha256sum
[gfwlist]: https://github.com/irorikon/proxy-rules/releases/latest/download/gfwlist.txt
[mrs-sha]: https://github.com/irorikon/proxy-rules/releases/latest/download/mrs.sha256sum
[srs-sha]: https://github.com/irorikon/proxy-rules/releases/latest/download/srs.sha256sum
[rules-sha]: https://github.com/irorikon/proxy-rules/releases/latest/download/rules.sha256sum
[releases]: https://github.com/irorikon/proxy-rules/releases/latest

