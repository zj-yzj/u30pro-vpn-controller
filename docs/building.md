# 构建与验证

[English](building.en.md) · [返回首页](../README.md)

从仓库根目录开始。准备 Node.js 18+、npm、Go 1.27、PowerShell 7、JDK 17、Android Platform 35 和 Build Tools 35。构建者自行提供 SDK 和签名材料。

安装用户直接查看 [v2.2.0-rc.2 预发布页](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0-rc.2) 和[安装说明](install.md)。本候选版支持全新安装和[从官方 v1.3.0 升级](upgrade.md)，实机验收尚未完成。自签名构建不能直接更新官方签名的应用。

## 双入口发布构建

`release/build.ps1` 构建 Linux/arm64 的 `u30setup`、`webctl` 和 `webbridge`，签署圆屏 APK，再将生成的 Magisk ZIP 原样嵌入安装器 APK。构建包包含两份模式配置和三份本地 MRS 规则。规则摘要固定在 `release/rules.json`，Mihomo 核心单独提供，安装时从[设备本地或上游](install.md#mihomo-核心)获取并核验。

先用 `npm ci` 安装锁定依赖，也可将 `U30PRO_NODE_RUNTIME` 指向源码树外已安装依赖的 npm 项目目录。准备干净的 Git 工作区、工具路径、源码树外的**全新空输出目录**和专用发行 keystore、密码文件与 alias，设置下列变量后执行。

```powershell
./release/build.ps1 -Go $goExe -JavaHome $jdkHome -AndroidJar $androidJar `
  -BuildTools $buildTools -OutputDir $releaseOut -Keystore $releaseKeystore `
  -KeystorePasswordFile $passwordFile -KeyAlias $keyAlias
./release/verify.ps1 -Assets $releaseOut
```

`-Node` 可指定 Node.js 路径。校验脚本会拒绝带有未提交修改的构建记录。自签构建可用 `-ExpectedCertificateSHA256` 传入预先从可信签名材料核对的证书指纹。请另用 Android Build Tools 的 `apksigner verify --print-certs` 核验两份 APK 的签名。妥善备份发行身份，私钥和密码保存在仓库外。

仅本次 RC2 角标修订使用可选参数 `-ReuseRC2ControlAPK`，指向从原版官方 RC2 模块提取的圆屏 APK。构建器会核对固定 SHA-256 和签名，并与重新编译的清单、DEX 和资源逐项比对。普通构建省略此参数。网页角标和预览从 `package.json` 读取版本，打包时会核对两份 APK、三个 Go 程序及 Magisk 模块的版本。

上传文件仅为 `U30ProVPN-2.2.0-rc.2-Magisk.zip`、`U30ProVPN-2.2.0-rc.2-Installer.apk`、`U30ProVPN.txt`、`APK-CERTIFICATE.txt`、`release-manifest.json`、`SHA256SUMS`。请将 `work/` 中的中间文件留在本地。`installer-app/build.ps1` 可单独使用 `-ModuleZip` 编译安装器，参数与主机测试见[安装器说明](../installer-app/README.md)。

发布前核对 `release-manifest.json` 中的源码提交、双配置和三份规则摘要。确认内嵌 ZIP 与外部模块一致。发布说明应列出本次测试结果及跳过项。主机验证与设备验收分开记录，详见[测试记录](testing.md)。

## 网页插件与离线预览

```sh
npm ci
npm test
npm run test:release
npm run build
npm run test:preview
```

具体输出目录与预览命令见 `web-manager/ui/README.md`。预览使用模拟数据，不读取设备订阅，也不连接真实网关。node-forge 版本由 lockfile 固定，构建同时核对其发行文件摘要并保留 BSD 许可头。

## Go 后端

确保 `javac` 和 `java` 位于 PATH，以运行 Java/Go 加密互操作测试；缺少 JDK 时该项可能跳过。

```sh
cd web-manager
go test -count=1 ./...
go test -count=1 -tags diagnostic ./...
go vet ./...
go vet -tags diagnostic ./...
```

设备程序使用 Linux/arm64。使用 PowerShell 时，在 `web-manager/` 执行以下命令。

```powershell
$env:CGO_ENABLED = '0'
$env:GOOS = 'linux'
$env:GOARCH = 'arm64'
go build -trimpath -ldflags='-s -w' -o build/webctl ./cmd/webctl
go build -trimpath -ldflags='-s -w' -o build/webbridge ./cmd/nativebridge
```

这些环境变量仅供交叉编译；运行主机测试前应清除 `GOOS`、`GOARCH` 的交叉编译设置。输出目录由 Git 忽略。Release 模块会包含编译后的项目程序。

## Android 应用

构建入口为 `native-manager/build.ps1`，支持显式指定工具链和输出目录，默认不需要私钥。参数和签名选项见 `native-manager/README.md`。构建运行主机加密与手势测试；圆屏几何还可单独验证：

```sh
node native-manager/android/tests/round-screen-geometry.mjs
```

## 发布前检查

```sh
node scripts/check-publication.mjs
node scripts/check-doc-links.mjs
```

发布检查会报告相对路径、行号和问题类别，涵盖目录结构、敏感文件类型、个人路径、私钥文本和非示例订阅凭据等常见问题。链接检查验证本地 Markdown 文件和图片引用。发布前结合检查结果审阅改动，并从源码目录移出构建生成物与依赖缓存。
