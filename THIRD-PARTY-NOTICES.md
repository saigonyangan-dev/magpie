# Third-party notices

## magpie

Relay Launcher is built on magpie, which is licensed under the MIT License.
Copyright yetone. See LICENSE.

## ZCode model rules

`third_party/zcode/config/provider/zcode-builtin.json` is from
[zai-org/ZCode](https://github.com/zai-org/ZCode) `config/provider/zcode-builtin.json`
(revision 44). Copyright Z.ai. Licensed under the Apache License, Version 2.0.
The license text is `third_party/zcode/LICENSE`. A notice of the copy and of
our changes is `third_party/zcode/NOTICE`.

`internal/caps/rules.json` is derived from that file. Patterns that began or
ended with `.*` are anchored to the model id, and GLM-5.4, GLM-5.3 and
GLM-5.2 follow Zhipu's published parameter guide where ZCode's broader
`glm-5` rule disagreed. See `third_party/zcode/NOTICE`.
