# V2bX

[![](https://img.shields.io/badge/TgChat-UnOfficialV2Board%E4%BA%A4%E6%B5%81%E7%BE%A4-green)](https://t.me/unofficialV2board)
[![](https://img.shields.io/badge/TgChat-YuzukiProjects%E4%BA%A4%E6%B5%81%E7%BE%A4-blue)](https://t.me/YuzukiProjects)

A V2board node server based on multi core, modified from XrayR.  
一个基于多种内核的V2board节点服务端，修改自XrayR，支持V2ay,Trojan,Shadowsocks协议。

**注意： 本项目需要搭配[修改版V2board](https://github.com/wyx2685/v2board)**

## 特点

* 永久开源且免费。
* 支持Vmess/Vless, Trojan， Shadowsocks, Hysteria1/2多种协议。
* 支持Vless和XTLS等新特性。
* 支持单实例对接多节点，无需重复启动。
* 支持限制在线IP。
* 支持限制Tcp连接数。
* 支持节点端口级别、用户级别限速。
* 配置简单明了。
* 修改配置自动重启实例。
* 支持多种内核，易扩展。
* 支持条件编译，可仅编译需要的内核。

## 功能介绍

| 功能        | v2ray | trojan | shadowsocks | hysteria1/2 |
|-----------|-------|--------|-------------|----------|
| 自动申请tls证书 | √     | √      | √           | √        |
| 自动续签tls证书 | √     | √      | √           | √        |
| 在线人数统计    | √     | √      | √           | √        |
| 审计规则      | √     | √      | √           | √         |
| 自定义DNS    | √     | √      | √           | √        |
| 在线IP数限制   | √     | √      | √           | √        |
| 连接数限制     | √     | √      | √           | √         |
| 跨节点IP数限制  |√      |√       |√            |√          |
| 按照用户限速    | √     | √      | √           | √         |
| 动态限速(未测试) | √     | √      | √           | √         |

## TODO

- [ ] 重新实现动态限速
- [ ] 完善使用文档

## 软件安装

### 一键安装

```
wget -N https://raw.githubusercontent.com/wyx2685/V2bX-script/master/install.sh && bash install.sh
```

### 手动安装

[手动安装教程](https://v2bx.v-50.me/v2bx/v2bx-xia-zai-he-an-zhuang/install/manual)

## 构建
``` bash
# 通过-tags选项指定要编译的内核， 可选 xray， sing, hysteria2
GOEXPERIMENT=jsonv2 go build -v -o build_assets/V2bX -tags "sing xray hysteria2 with_quic with_grpc with_utls with_wireguard with_acme with_gvisor" -trimpath -ldflags "-X 'github.com/InazumaV/V2bX/cmd.version=$version' -s -w -buildid="
```

## 配置文件及详细使用教程

[详细使用教程](https://v2bx.v-50.me/)

### Xboard 机器令牌（可选）

新版 Xboard 提供机器级通讯令牌（`/api/v2/server/*`）。与面板全局的通讯密钥 `server_token` 不同，机器令牌只能访问绑定在该机器上且已启用的节点，并可在面板中单独停用，单台服务器泄露不会影响其他节点。

在节点配置中填写 `MachineID`（面板中机器的 ID）即可启用，此时 `ApiKey` 填写该机器的令牌：

```json
{
  "ApiHost": "https://panel.example.com",
  "ApiKey": "机器令牌",
  "MachineID": 3,
  "NodeID": 33,
  "NodeType": "vless"
}
```

- `MachineID` 未填写或为 `0` 时，沿用原有的 `/api/v1/server/UniProxy/*` 接口与全局通讯密钥，行为不变。
- `MachineID` 大于 0 时，改用 `/api/v2/server/*`，请求参数为 `machine_id`、`node_id`、`token`；`NodeID` 必须是绑定在该机器上的节点 ID（不支持节点 code），否则面板返回 `Node not found on this machine`。
- `NodeType` 仍需正确填写，V2bX 依此解析节点配置。

### Xboard 兼容说明

V2bX 在使用机器令牌，或面板下发的节点配置带有 `protocol` 字段（Xboard 2025-11 起的版本都会下发）时，按 Xboard 的约定处理以下两项：

- **VLESS 加密**：Xboard 节点设置中「VLESS Encryption」的 decryption（`xray vlessenc` 生成的服务端串）会原样交给 xray 内核，格式由 xray-core 校验，错误时节点启动失败并报错。只有 xray 内核支持 VLESS 加密：sing 内核会记录警告并按不加密运行；xray 内核开启 `EnableFallback` 时也无法加密（xray-core 不允许回落与加密同时使用），同样只记录警告。
- **Hysteria / Hysteria2 带宽**：Xboard 的「上行 / 下行带宽」按客户端视角填写，订阅中的 up 是客户端上传、down 是客户端下载。V2bX 会对调后再交给内核：服务端发送上限取「下行带宽」，服务端接收上限取「上行带宽」，和客户端订阅保持一致。修改版 V2board 按服务端视角下发，不做对调。

## 免责声明

* 此项目用于本人自用，因此本人不能保证向后兼容性。
* 由于本人能力有限，不能保证所有功能的可用性，如果出现问题请在Issues反馈。
* 本人不对任何人使用本项目造成的任何后果承担责任。
* 本人比较多变，因此本项目可能会随想法或思路的变动随性更改项目结构或大规模重构代码，若不能接受请勿使用。

## 赞助

[赞助链接](https://v-50.me/)

## Thanks

* [Project X](https://github.com/XTLS/)
* [V2Fly](https://github.com/v2fly)
* [VNet-V2ray](https://github.com/ProxyPanel/VNet-V2ray)
* [Air-Universe](https://github.com/crossfw/Air-Universe)
* [XrayR](https://github.com/XrayR/XrayR)
* [sing-box](https://github.com/SagerNet/sing-box)

## Stars 增长记录

[![Stargazers over time](https://starchart.cc/wyx2685/V2bX.svg)](https://starchart.cc/wyx2685/V2bX)
