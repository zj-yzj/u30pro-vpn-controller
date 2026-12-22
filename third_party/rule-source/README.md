# Rule data for the B23 controller

Source snapshot from [MetaCubeX/meta-rules-dat](https://github.com/MetaCubeX/meta-rules-dat/tree/72a5474a02fc0877e3471fb9fe37c6c9ddc012cd/geo). Both formats are byte-for-byte copies, renamed locally. See [license](../licenses/meta-rules-dat/LICENSE) and [notices](../../THIRD_PARTY_NOTICES.md).

| Local stem | Upstream stem in geo/ | Behavior |
| --- | --- | --- |
| cn-domain | geosite/cn | domain |
| private-domain | geosite/private | domain |
| cn-ip | geoip/cn | ipcidr |

From the repository root, use Mihomo v1.19.32 to reproduce the binary files in a temporary directory. The following example writes into a new output directory.

~~~sh
mkdir -p build/rules
mihomo convert-ruleset domain text third_party/rule-source/cn-domain.list build/rules/cn-domain.mrs
mihomo convert-ruleset domain text third_party/rule-source/private-domain.list build/rules/private-domain.mrs
mihomo convert-ruleset ipcidr text third_party/rule-source/cn-ip.list build/rules/cn-ip.mrs
~~~

Compare the outputs with [the pinned SHA-256 values](../../release/rules.json). The publication check also pins the source lists. The packaged module only needs the compiled rules, the notices and the license.
