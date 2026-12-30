#!/usr/bin/env bash
# The A57 onward predecessor pins, moved here unchanged and in source order
# from verify-public-key-lineage-coordinates.sh when that file reached the
# 300-line source limit and verify-public-key-lineage-shipped-pins.sh (A31
# through A56) had no room left for another block. The lineage verifier
# sources this helper right after that one and before the coordinates helper.
# The active phase chain stays in the coordinates file.
# Published pins are never rewritten; later carries append here.
# A57 shipped the same fifteen-asset set as A56 under the same owner, all
# measured from the immutable release 473034595. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A57_RELEASE_ID='473034595'
readonly A57_COMMIT_SHA='b14de2a283d806df6acc4889c10d2b948cf39e74'
readonly A57_TREE_SHA='7ded944dfe7f65ffe7ac885fdf5e643f7758d1d2'
readonly A57_TAG_OBJECT_SHA='0ded1326347d606a204df3ab24a84deb3a58fa32'
readonly A57_CHECKSUMS_SHA256='c1f8086dd7e00d6a7d64a9356f75f3ebc3167a157a7721c366a9de556f389160'
readonly A57_AMD64_ARCHIVE_SHA256='556a10d906966ff9b1b0047bf959fda60ac921a5dc85c546661a09b8946df859'
readonly A57_ARM64_ARCHIVE_SHA256='37397913c297fca0715bf4f89ddb51a9166ece610426d968dea9279cb1174cd7'
readonly A57_LINUX_AMD64_ARCHIVE_SHA256='72d3d1bc2fa36a1fd6661fa66f8ff270d38bd737179a8bffe45cb24f2fb7fbbd'
readonly A57_LINUX_ARM64_ARCHIVE_SHA256='508b48c48720d52fd0497f49c21898137f6013585804d58e82c469f6aebf533c'
readonly A57_AMD64_MANIFEST_SHA256='22b67a00d619a23318fa7de6cde0080eaebdef575d7207446d6838ffe77bcf47'
readonly A57_ARM64_MANIFEST_SHA256='ad0be1551f9daf7dea10cb57ba9a2203dcab95fcf7832ee813b00abbc8a4586b'
# A58 shipped the same fifteen-asset set as A57 under the same owner, all
# measured from the immutable release 474608716. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A58_RELEASE_ID='474608716'
readonly A58_COMMIT_SHA='069d4de37fc063cdfe05eb78475e44a273c662e3'
readonly A58_TREE_SHA='c705dfafbbd32ca634e9b140ced7d3d3db6595a9'
readonly A58_TAG_OBJECT_SHA='7fb7f8111a6af995c73565b3d86ba60978a10e01'
readonly A58_CHECKSUMS_SHA256='72e8958679ef5c08fc315c8eab24171ce00114ef50a4f14f0532f6f7c21bc397'
readonly A58_AMD64_ARCHIVE_SHA256='b31770a765205c8c7df5e71c4980d9dcad3ce7e6516b6f18817c1f032ce71533'
readonly A58_ARM64_ARCHIVE_SHA256='c0696a3969cc422f2536e4a8c1b3844be9e45ad686291c2263e7131b803e81a4'
readonly A58_LINUX_AMD64_ARCHIVE_SHA256='53f5d9d5fed0494fcca8cae905b23de885f0fde1dfc86f02f39cd1c1572c2f1d'
readonly A58_LINUX_ARM64_ARCHIVE_SHA256='f404c6211eaf0e54d7b97f7087cb3868fb923888c3c634ac76a6b59f1dace8ff'
readonly A58_AMD64_MANIFEST_SHA256='8178093bb41557cf146f8ec01b291ac0cd7064bbad989badbe2477c4999b4ca5'
readonly A58_ARM64_MANIFEST_SHA256='3a922121f9c2bb6f118abc327542c20f24ce39ba034a52d20836765c3d1aa88b'
# A59 shipped the same fifteen-asset set as A58 under the same owner, all
# measured from the immutable release 475597271. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A59_RELEASE_ID='475597271'
readonly A59_COMMIT_SHA='35c21b0210798931ebbbae8b950594d9906f9c97'
readonly A59_TREE_SHA='a98040b44efbab0f4a9b85814712a36621a65cf9'
readonly A59_TAG_OBJECT_SHA='e55ba8d0f538f2fdda6305b80862c95173fcb244'
readonly A59_CHECKSUMS_SHA256='87423a2bb361a707d1c2b0589c15acc786a038f7e1a5672c3ebea75aec44411b'
readonly A59_AMD64_ARCHIVE_SHA256='cde2cb6e95f05a5e2b0d7e7cadabc75871b7201c07e51a71da6287c46140d0a1'
readonly A59_ARM64_ARCHIVE_SHA256='7f59994fc7e652022a38d3ebb2d29a89a40440fccc5d1197862a504c6df44050'
readonly A59_LINUX_AMD64_ARCHIVE_SHA256='218523f5b3aad74b57bb852d46b604452ab5e17a51244e373bf9596b36d651b4'
readonly A59_LINUX_ARM64_ARCHIVE_SHA256='34f0f21bf84db68b18ac0ce8ba34c9ddd1c025cc6f9afe753237cf987f4503ed'
readonly A59_AMD64_MANIFEST_SHA256='698415cdbfde0d9894ff9b132cd08984255f68f86b28a60ca398365ee3ee0308'
readonly A59_ARM64_MANIFEST_SHA256='0b8ef3f158a75e28083e274b791bd56eff5080ca6992b3d260bf371110e45095'
# A60 shipped the same fifteen-asset set as A59 under the same owner, all
# measured from the immutable release 476512693. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A60_RELEASE_ID='476512693'
readonly A60_COMMIT_SHA='dd0e88f4038027259e7dbf5c68061876203929eb'
readonly A60_TREE_SHA='661a474229701ca5862b3b4b7d1f9a72441484a7'
readonly A60_TAG_OBJECT_SHA='bd66aa7ff329ca41a308a50cb7a68df9e10f03d0'
readonly A60_CHECKSUMS_SHA256='4f3c08128435e4fd6a323837f8a8481fb7c94a96d122201e0c040e33b62a404a'
readonly A60_AMD64_ARCHIVE_SHA256='331e27992b0751a6dc53d2c2db1ced9a1a1956e534a073df2253b86237fd869c'
readonly A60_ARM64_ARCHIVE_SHA256='1b40ff1b10024c94b905d8d6ac6e36d97cd392860357901ebc7fa3bf520ff92f'
readonly A60_LINUX_AMD64_ARCHIVE_SHA256='89180a13c66ebc027566c827bf9975d7b1d441e53e62cafdd7804336d1d2c3ee'
readonly A60_LINUX_ARM64_ARCHIVE_SHA256='18c99c5fc3b3c361edcdd1f584b643a69d53808501950e5e7f30d9d286930275'
readonly A60_AMD64_MANIFEST_SHA256='7aa07d5ea5f64a004833caf481c25982fc50297cd2233c54cc5b075f58f7a166'
readonly A60_ARM64_MANIFEST_SHA256='bab125251b03de7d553d76721252fd648161258df647e5a6a5f329c3a2d9062c'
# A61 shipped the same fifteen-asset set as A60 under the same owner, all
# measured from the immutable release 476913061. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A61_RELEASE_ID='476913061'
readonly A61_COMMIT_SHA='8b7cfc7e0d38a152ddbaf7ecb3840bf0b16a8ba8'
readonly A61_TREE_SHA='33792fa57aeec6959e7039212c803543dcbaf864'
readonly A61_TAG_OBJECT_SHA='0a33f0bcdcc5fa01b8f4de29ae5d1847471a8094'
readonly A61_CHECKSUMS_SHA256='95e084663c5a3cb928bfe6061b0e5cdfdd936a9b5408f8508e254ea7cb756484'
readonly A61_AMD64_ARCHIVE_SHA256='2c8618b561f189c930b3993979302672c600d8732796060321c23587d4a6259a'
readonly A61_ARM64_ARCHIVE_SHA256='60d178dc00bf73c5fd2827c4d01ae8f888868b6f6aa7c9e1e971de1009d5b753'
readonly A61_LINUX_AMD64_ARCHIVE_SHA256='4a1a75053aa451c1cbea3fd42bb465ab733af2fd6f6713105660705a8c7dbc94'
readonly A61_LINUX_ARM64_ARCHIVE_SHA256='7b79cd30638ce5ed663d98f9e59fbbb1637ae33e22b5eff1fafae37cabf6e125'
readonly A61_AMD64_MANIFEST_SHA256='60f4aecd6a6c6fe0fbc0f58abf2c8c6cdf13e2f54335a055bb2257395291ce9a'
readonly A61_ARM64_MANIFEST_SHA256='37393e7f38060dc0bd36be13f7f0d8c9825d4b62d2c7eeb8dd7ca2384b3e721f'
# A62 shipped the same fifteen-asset set as A61 under the same owner, all
# measured from the immutable release 477404484. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A62_RELEASE_ID='477404484'
readonly A62_COMMIT_SHA='1a988119a2f0d19a635dce08d1832025ea4fb84c'
readonly A62_TREE_SHA='d8d97194e29b346c92388d20b32a9882c5e80e35'
readonly A62_TAG_OBJECT_SHA='bb06c788f1d6e105bef27e1defab63799234a64b'
readonly A62_CHECKSUMS_SHA256='5b53668225a42c86e82af6244a8e410f0bb8f10c8ce376292669891feac2764e'
readonly A62_AMD64_ARCHIVE_SHA256='b7a612546454e20b561e2d6d6cbad54adde94984ded0153e7d2d2f61d233ee0a'
readonly A62_ARM64_ARCHIVE_SHA256='3968c30989bb90fbf02332d2fa5950a73c5c1693e5b0137187dd640c467b91a1'
readonly A62_LINUX_AMD64_ARCHIVE_SHA256='38797e8b0cac98168a826bed2854e79a5e04b8e30b7361ee4a782752cb0d9839'
readonly A62_LINUX_ARM64_ARCHIVE_SHA256='ca443c770fb7a1793f5115d776d73574571cc65bc1e02419f215e809e9413047'
readonly A62_AMD64_MANIFEST_SHA256='f88f3b8aff2fd8f259557469ffb19106c7bde69632b39516c7a759ac3894c93a'
readonly A62_ARM64_MANIFEST_SHA256='77b8d402681133839d97d76b3879ae29cb847134e527cff2c25c2d63f8f305af'
# The A0 through A60 phase chain (repository, tag, version) moved here unchanged
# from verify-public-key-lineage-coordinates.sh when the A65 and A71 moves would have
# passed its 300-line source limit.
readonly A0_REPOSITORY='Insajin/autopus-adk' A0_TAG='v0.50.69' A0_VERSION='0.50.69'
readonly A1_REPOSITORY='Insajin/autopus-adk' A1_TAG='v0.50.70' A1_VERSION='0.50.70'
readonly A2_REPOSITORY='Insajin/autopus-adk' A2_TAG='v0.50.71' A2_VERSION='0.50.71'
readonly A3_TAG='v0.50.72' A3_VERSION='0.50.72'
readonly A3_REPOSITORY='Insajin/autopus-adk' A4_TAG='v0.50.73' A4_VERSION='0.50.73'
readonly A4_REPOSITORY='Insajin/autopus-adk' A5_TAG='v0.50.74' A5_VERSION='0.50.74'
readonly A5_REPOSITORY='Insajin/autopus-adk' A6_TAG='v0.50.77' A6_VERSION='0.50.77'
readonly A6_REPOSITORY='Insajin/autopus-adk' A7_TAG='v0.50.78' A7_VERSION='0.50.78'
readonly A7_REPOSITORY='Insajin/autopus-adk' A8_TAG='v0.50.79' A8_VERSION='0.50.79'
readonly A8_REPOSITORY='Insajin/autopus-adk' A9_TAG='v0.50.80' A9_VERSION='0.50.80'
readonly A9_REPOSITORY='Insajin/autopus-adk' A10_TAG='v0.50.81' A10_VERSION='0.50.81'
readonly A10_REPOSITORY='Insajin/autopus-adk' A11_TAG='v0.50.82' A11_VERSION='0.50.82'
readonly A11_REPOSITORY='Insajin/autopus-adk' A12_TAG='v0.50.83' A12_VERSION='0.50.83'
readonly A12_REPOSITORY='Insajin/autopus-adk' A13_TAG='v0.50.84' A13_VERSION='0.50.84'
readonly A13_REPOSITORY='Insajin/autopus-adk' A14_TAG='v0.50.85' A14_VERSION='0.50.85'
readonly A14_REPOSITORY='Insajin/autopus-adk' A15_TAG='v0.50.86' A15_VERSION='0.50.86'
readonly A15_REPOSITORY='Insajin/autopus-adk' A16_TAG='v0.50.87' A16_VERSION='0.50.87'
readonly A16_REPOSITORY='Insajin/autopus-adk' A17_TAG='v0.50.88' A17_VERSION='0.50.88'
readonly A17_REPOSITORY='Insajin/autopus-adk' A18_TAG='v0.50.89' A18_VERSION='0.50.89'
readonly A18_REPOSITORY='Insajin/autopus-adk' A19_TAG='v0.50.90' A19_VERSION='0.50.90'
readonly A19_REPOSITORY='Insajin/autopus-adk' A20_TAG='v0.50.91' A20_VERSION='0.50.91'
readonly A20_REPOSITORY='Insajin/autopus-adk' A21_TAG='v0.50.92' A21_VERSION='0.50.92'
readonly A21_REPOSITORY='Insajin/autopus-adk' A22_TAG='v0.50.109' A22_VERSION='0.50.109'
readonly A22_REPOSITORY='Insajin/autopus-adk' A23_TAG='v0.50.111' A23_VERSION='0.50.111'
readonly A23_REPOSITORY='Insajin/autopus-adk' A24_TAG='v0.50.113' A24_VERSION='0.50.113'
readonly A24_REPOSITORY='Insajin/autopus-adk' A25_TAG='v0.50.114' A25_VERSION='0.50.114'
readonly A25_REPOSITORY='Insajin/autopus-adk' A26_TAG='v0.50.115' A26_VERSION='0.50.115'
readonly A26_REPOSITORY='Insajin/autopus-adk' A27_TAG='v0.50.116' A27_VERSION='0.50.116'
readonly A27_REPOSITORY='Insajin/autopus-adk' A28_TAG='v0.50.117' A28_VERSION='0.50.117'
readonly A28_REPOSITORY='Insajin/autopus-adk' A29_TAG='v0.50.118' A29_VERSION='0.50.118'
readonly A29_REPOSITORY='autopus-ai/autopus-adk' A30_TAG='v0.50.119' A30_VERSION='0.50.119'
readonly A30_REPOSITORY='autopus-ai/autopus-adk' A31_TAG='v0.50.120' A31_VERSION='0.50.120'
readonly A31_REPOSITORY='autopus-ai/autopus-adk' A32_TAG='v0.50.121' A32_VERSION='0.50.121'
readonly A32_REPOSITORY='autopus-ai/autopus-adk' A33_TAG='v0.50.122' A33_VERSION='0.50.122'
readonly A33_REPOSITORY='autopus-ai/autopus-adk' A34_TAG='v0.50.123' A34_VERSION='0.50.123'
readonly A34_REPOSITORY='autopus-ai/autopus-adk' A35_TAG='v0.50.125' A35_VERSION='0.50.125'
readonly A35_REPOSITORY='autopus-ai/autopus-adk' A36_TAG='v0.50.127' A36_VERSION='0.50.127'
readonly A36_REPOSITORY='autopus-ai/autopus-adk' A37_TAG='v0.50.128' A37_VERSION='0.50.128'
readonly A37_REPOSITORY='autopus-ai/autopus-adk' A38_TAG='v0.50.131' A38_VERSION='0.50.131'
readonly A38_REPOSITORY='autopus-ai/autopus-adk' A39_TAG='v0.50.132' A39_VERSION='0.50.132'
readonly A39_REPOSITORY='autopus-ai/autopus-adk' A40_TAG='v0.50.133' A40_VERSION='0.50.133'
readonly A40_REPOSITORY='autopus-ai/autopus-adk' A41_TAG='v0.51.0' A41_VERSION='0.51.0'
readonly A41_REPOSITORY='autopus-ai/autopus-adk' A42_TAG='v0.51.1' A42_VERSION='0.51.1'
readonly A42_REPOSITORY='autopus-ai/autopus-adk' A43_TAG='v0.51.2' A43_VERSION='0.51.2'
readonly A43_REPOSITORY='autopus-ai/autopus-adk' A44_TAG='v0.51.3' A44_VERSION='0.51.3'
readonly A44_REPOSITORY='autopus-ai/autopus-adk' A45_TAG='v0.51.4' A45_VERSION='0.51.4'
readonly A45_REPOSITORY='autopus-ai/autopus-adk' A46_TAG='v0.51.5' A46_VERSION='0.51.5'
readonly A46_REPOSITORY='autopus-ai/autopus-adk' A47_TAG='v0.51.6' A47_VERSION='0.51.6'
readonly A47_REPOSITORY='autopus-ai/autopus-adk' A48_TAG='v0.51.7' A48_VERSION='0.51.7'
readonly A48_REPOSITORY='autopus-ai/autopus-adk' A49_TAG='v0.51.8' A49_VERSION='0.51.8'
readonly A49_REPOSITORY='autopus-ai/autopus-adk' A50_TAG='v0.51.9' A50_VERSION='0.51.9'
readonly A50_REPOSITORY='autopus-ai/autopus-adk' A51_TAG='v0.51.10' A51_VERSION='0.51.10'
readonly A51_REPOSITORY='autopus-ai/autopus-adk' A52_TAG='v0.52.0' A52_VERSION='0.52.0'
readonly A52_REPOSITORY='autopus-ai/autopus-adk' A53_TAG='v0.53.0' A53_VERSION='0.53.0'
readonly A53_REPOSITORY='autopus-ai/autopus-adk' A54_TAG='v0.54.0' A54_VERSION='0.54.0'
readonly A54_REPOSITORY='autopus-ai/autopus-adk' A55_TAG='v0.55.0' A55_VERSION='0.55.0'
readonly A55_REPOSITORY='autopus-ai/autopus-adk' A56_TAG='v0.56.0' A56_VERSION='0.56.0'
readonly A56_REPOSITORY='autopus-ai/autopus-adk' A57_TAG='v0.57.0' A57_VERSION='0.57.0'
readonly A57_REPOSITORY='autopus-ai/autopus-adk' A58_TAG='v0.58.0' A58_VERSION='0.58.0'
readonly A58_REPOSITORY='autopus-ai/autopus-adk' A59_TAG='v0.59.0' A59_VERSION='0.59.0'
readonly A59_REPOSITORY='autopus-ai/autopus-adk' A60_TAG='v0.60.0' A60_VERSION='0.60.0'
readonly A60_REPOSITORY='autopus-ai/autopus-adk' A61_TAG='v0.60.1' A61_VERSION='0.60.1'
# A63 shipped the same fifteen-asset set as A62 under the same owner, all
# measured from the immutable release 477573984. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A63_RELEASE_ID='477573984'
readonly A63_COMMIT_SHA='b626e000ad0254488fe2a74b6b22106d5efbb27b'
readonly A63_TREE_SHA='730437fa32260869376ad0d14d9fccf728157fb0'
readonly A63_TAG_OBJECT_SHA='ac8cbd15c924eb71e951f006df67d13b0ba206b1'
readonly A63_CHECKSUMS_SHA256='6d72d7efac333ba647412107c9a185890f886ac35bb593ba9874e5393f16f411'
readonly A63_AMD64_ARCHIVE_SHA256='3ea438598e0cb9b840b560c40605ac829931a86fa82e0da470f004ce4768571e'
readonly A63_ARM64_ARCHIVE_SHA256='cd7c6065b4eb3594026db8222186df853295746fc93d51f49ea2aa3e14ccc8c1'
readonly A63_LINUX_AMD64_ARCHIVE_SHA256='0169174ea6014c8e5f4b2a119ce26c8b094eafc7b73d97995c0ff1fd0ec5927f'
readonly A63_LINUX_ARM64_ARCHIVE_SHA256='e021a22f9bb7478707822843e4a4489234db826bca567a8fb9d546e90d7e73d8'
readonly A63_AMD64_MANIFEST_SHA256='e7648ba2ca660a9fba5b9072515ef17572b99cfcedc3d673c1857a1ce0791341'
readonly A63_ARM64_MANIFEST_SHA256='11af0aaa6e0278dfca9b1f45857606448ea2fca45542268256bad610343eb2bc'
# A64 shipped the same fifteen-asset set as A63 under the same owner, all
# measured from the immutable release 478103098. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A64_RELEASE_ID='478103098'
readonly A64_COMMIT_SHA='9c36a402b8133367f0b7907f518ec191a752f1f5'
readonly A64_TREE_SHA='276c64bc2277f027fb2aa3306bdd80d57863e535'
readonly A64_TAG_OBJECT_SHA='e95fcf6cdd2c62e4d0ce7db440a4a55a295bc1fd'
readonly A64_CHECKSUMS_SHA256='3a0fe42e675c9ad7470b5fe7b7f49102db0090c1dc648960c2035401148a52eb'
readonly A64_AMD64_ARCHIVE_SHA256='773c967790a71269bde70c9a78ea3fcc530729e2724514a9c1653d7e4b4bb6c1'
readonly A64_ARM64_ARCHIVE_SHA256='16b2b38d6c4a709cdf565157b1743c014473ac0d8b2190dda5fcc95b4f8fcb94'
readonly A64_LINUX_AMD64_ARCHIVE_SHA256='86da486204ebfe98746de48d0d4013c9966d9ec98ba4cb5ae132406b0eb6421d'
readonly A64_LINUX_ARM64_ARCHIVE_SHA256='f2063de0ff95c034a93f0bea71ad9aaa1fefc6d060a6d14ca91aa71f3bbedb21'
readonly A64_AMD64_MANIFEST_SHA256='1c7ba099251ff7784927d03b66bb2fab41b3de547df1b2715e6262a0d6526d99'
readonly A64_ARM64_MANIFEST_SHA256='c601b841b5aebbae480ead0fb1d384a7a852fb649b270bc35f10f7058f3c7713'
# A65 shipped the same fifteen-asset set as A64 under the same owner, all
# measured from the immutable release 479069089. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A65_RELEASE_ID='479069089'
readonly A65_COMMIT_SHA='e939df5cbe63909e6946eea9a8aa69b01ede065f'
readonly A65_TREE_SHA='dd8af5cb66af6a51741386d3268faac9bd23fe47'
readonly A65_TAG_OBJECT_SHA='753fcad0248f5fbe858cdd2e2144cc976a3b2e64'
readonly A65_CHECKSUMS_SHA256='1e9d26850b9ebf0ed62c8c66b68e50123709f1f2b006234b01b2e87bdee9b60b'
readonly A65_AMD64_ARCHIVE_SHA256='aa2c8ede86a79f4bccd12b658da0a9c74ae4651b893294c249080a94b7b7d72c'
readonly A65_ARM64_ARCHIVE_SHA256='2ea16ff1227843d404581cad31b0c8ee1ffc1dfeae5ab61aad7392b2bfb52940'
readonly A65_LINUX_AMD64_ARCHIVE_SHA256='8429ad03332e17f97b330688d00a8cf3c6d247133a60730054c635160d444fd3'
readonly A65_LINUX_ARM64_ARCHIVE_SHA256='c736725f09234852ff99cad2c34316c53594386f65232ee96bbcc0bc32ff66b8'
readonly A65_AMD64_MANIFEST_SHA256='2117e408674eeb09a0c4d75120a12904e0ffada804f2dd09a2e41376d40fc7bc'
readonly A65_ARM64_MANIFEST_SHA256='324cd3617035834135aa63034d638626415b6ff5ed302be1e0375d6b255b0306'
# A66 shipped the same fifteen-asset set as A65 under the same owner, all
# measured from the immutable release 479508114. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A66_RELEASE_ID='479508114'
readonly A66_COMMIT_SHA='4d0d290de85d7c7b471945ec2e8ae61d340b0b00'
readonly A66_TREE_SHA='4c2a920d823a9144fda5d6a6ccc0f106e0d81eee'
readonly A66_TAG_OBJECT_SHA='e77bc1b9ffc9ff3e22f1d0452a8c647720d7156e'
readonly A66_CHECKSUMS_SHA256='7d0d2f118b5f97a8f59cb991864563f3996001c96fcfff905aa5d9403dd9ad1a'
readonly A66_AMD64_ARCHIVE_SHA256='518110c619fafc5a09f353bec1afbd50155420ead22edef2cb584078b3849995'
readonly A66_ARM64_ARCHIVE_SHA256='2051c636f0c6527f5e5a98f42405c5d60084a197ef9550538b9c1c55edf89640'
readonly A66_LINUX_AMD64_ARCHIVE_SHA256='124a68ac314a9b29111e554cbc55606e61335493afddb0114a7bcad2c67af5ed'
readonly A66_LINUX_ARM64_ARCHIVE_SHA256='3c773f74da4a14746c8fb9360af06dd226d080ce8aaa16bb35f819b0d689083c'
readonly A66_AMD64_MANIFEST_SHA256='e4677fef2e786dbd3b740d0e79ee62417d16c2ee79e45df55e67172f4eb2276c'
readonly A66_ARM64_MANIFEST_SHA256='444ae87b2271a7fb95a3890b20bac1824071b4b323bbcff53ce42983e3436a1f'
# A67 shipped the same fifteen-asset set as A66 under the same owner, all
# measured from the immutable release 479945630. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A67_RELEASE_ID='479945630'
readonly A67_COMMIT_SHA='ce5b261582ea97f9e614169b2619db417b6d5b5e'
readonly A67_TREE_SHA='0e80e2e1a342eec5485ec6882105c764c629de70'
readonly A67_TAG_OBJECT_SHA='29f835c8ec1ef778d1abf472dcde4e8285a1f639'
readonly A67_CHECKSUMS_SHA256='40cb3507a85bafcb9bade142a9e75535d7890af8e48bd4d8b8ba7d11ed59de8a'
readonly A67_AMD64_ARCHIVE_SHA256='d764d97fc0147c00b9046110ee31b5798c7bb1a1c2cb1d7b822c904259ebd7c5'
readonly A67_ARM64_ARCHIVE_SHA256='4dcfef746f225084916576b50fd153d6fece2871142e7ef4a2db66ffa48609a5'
readonly A67_LINUX_AMD64_ARCHIVE_SHA256='2a485f81206864db9e143cea9ff8d2f2bfe1a1ffeba50ca918b59651a4323b1e'
readonly A67_LINUX_ARM64_ARCHIVE_SHA256='8920da7f25483b8d6dc1774658dc2d84be077833fa18e42f0034e812d643bd65'
readonly A67_AMD64_MANIFEST_SHA256='7b7f9e6027376e7301634ccfecf6fa451f611f921dae8ef803f240b6933a79cc'
readonly A67_ARM64_MANIFEST_SHA256='36a4cec1018e036ecabc956fa9a38d08c6302573e4ad2f7428f0f6529bc77546'
# A68 shipped the same fifteen-asset set as A67 under the same owner, all
# measured from the immutable release 480862671. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A68_RELEASE_ID='480862671'
readonly A68_COMMIT_SHA='35db41d307840f77562902f41719e412c092210c'
readonly A68_TREE_SHA='16cb996f61aa0cad75461a8c9fd592987ae9cf7b'
readonly A68_TAG_OBJECT_SHA='9a26491e3dc3375297b4373e9665961bd434c38f'
readonly A68_CHECKSUMS_SHA256='01ccc5d95ff8ebe42e683d9e3fcc687a970ceac4a930f2b0c7d34ec873f71440'
readonly A68_AMD64_ARCHIVE_SHA256='cbf5b7a5dbe628c9a751713af371f92fe37c57b13e6ec6b870b8f1b693e88bfe'
readonly A68_ARM64_ARCHIVE_SHA256='a978483dab815cb846772f146c96fc7e682372eb8f2c2472e7244daf742023c8'
readonly A68_LINUX_AMD64_ARCHIVE_SHA256='2ba2cb67132f475127090749eb2a1963c0ad5ed2e489d58ffb4e926534f3ed57'
readonly A68_LINUX_ARM64_ARCHIVE_SHA256='9492cecea8416ed0617d9ca06e5bf0108ffaac09973443208e4c40e69564c594'
readonly A68_AMD64_MANIFEST_SHA256='58dcedfb299b4a9e3f169819457b21e10c8d38448156a6f9822219ea21455214'
readonly A68_ARM64_MANIFEST_SHA256='73d230be978057842fd7a6dc15e2b962a867e1c7c2e517bd69aa8cc21a18289c'
# A69 shipped the same fifteen-asset set as A68 under the same owner, all
# measured from the immutable release 481053918. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A69_RELEASE_ID='481053918'
readonly A69_COMMIT_SHA='bfbca9318b3fdd144245aa40e142fc7391c0f560'
readonly A69_TREE_SHA='87f3653eb779a044244177f5e00df69c91aeffc7'
readonly A69_TAG_OBJECT_SHA='d580539a0d0b6a6db5263247acc7ebece45fe734'
readonly A69_CHECKSUMS_SHA256='fcd587a40d00bff672fcf6275e72e3480a5fe8ce60ce81949d74df3b74d148e3'
readonly A69_AMD64_ARCHIVE_SHA256='33faea4fbf02450987143aea18f6d08b44cd56f1b801b47cd0b327689c70b6ba'
readonly A69_ARM64_ARCHIVE_SHA256='13efa21579c670f9220836c2b2581933ab8c409eba4f3c9b3d1c6eb271646fc0'
readonly A69_LINUX_AMD64_ARCHIVE_SHA256='b2e57b3edb7a624a590cda1c0e2d6ebc8d3f1e89fb16f3f904fb07b54382cbc6'
readonly A69_LINUX_ARM64_ARCHIVE_SHA256='47cbefb5e19ddd15426beecbbe8f05fa11f542086c4c7c2c9b2a069781d477a9'
readonly A69_AMD64_MANIFEST_SHA256='22905e8e894d66a0b1869e5e2d83ae71e7bdde46e05c7707550f6659b33a53c9'
readonly A69_ARM64_MANIFEST_SHA256='28ae3c2d4bae16260477b46d26588b40bf19746a955227e8436e93e0445a74b7'
# A70 shipped the same fifteen-asset set as A69 under the same owner, all
# measured from the immutable release 484133113. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A70_RELEASE_ID='484133113'
readonly A70_COMMIT_SHA='4daf821907fc60a8a30647255a0642dbfaa77f50'
readonly A70_TREE_SHA='be40faadf9f3d02ced56bfb5820adbefc68428d0'
readonly A70_TAG_OBJECT_SHA='49b74e5879f2c87bac7aeb0de62fb872688448fd'
readonly A70_CHECKSUMS_SHA256='9f6aadf22bc7433a724504f7046eb95a098a7e3de60189767708a4cfe0c698d7'
readonly A70_AMD64_ARCHIVE_SHA256='965959aa0c07d40befea0788ecd782a6e787597ba7900fdf9c1eda4ce452557e'
readonly A70_ARM64_ARCHIVE_SHA256='adc40e07cc6a09024e0cae322df171b60baa84dbc46229590e91643d9fc82f5b'
readonly A70_LINUX_AMD64_ARCHIVE_SHA256='dd44523eef68203fad6bf3ed01792087b659177bab19cb78054ccb8a2a2b5b7e'
readonly A70_LINUX_ARM64_ARCHIVE_SHA256='ccb894e60569b0a186ce1abd2273607790f48c2b864485433a60b1a4a369557b'
readonly A70_AMD64_MANIFEST_SHA256='26725c425eccb3cc371bcf34fbdc4ecf7175cb9e58bd6be60eb00d2b8ba7ade7'
readonly A70_ARM64_MANIFEST_SHA256='9749ce5be0bbd1e3b726f629dc26089b1ad0f3933c690db36507e6aa4424a671'
# A71 shipped the same fifteen-asset set as A70 under the same owner, all
# measured from the immutable release 488709784. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A71_RELEASE_ID='488709784'
readonly A71_COMMIT_SHA='e59d733b8e0bd0b23e1cbccdf603a05b99262e66'
readonly A71_TREE_SHA='ecb227d87ef7b2434417ec3550dbdaedc46bd801'
readonly A71_TAG_OBJECT_SHA='61cec1251e90221ce44d8a6f44b18d1cceadfaae'
readonly A71_CHECKSUMS_SHA256='48c99355f6e65e3da558eaa41e7939ecf48807138c435d02bd7f581f840d2801'
readonly A71_AMD64_ARCHIVE_SHA256='facecd2a4577fe48e9e71e8e05e39ebb612e9a6cec230228a18ad2111c9f5274'
readonly A71_ARM64_ARCHIVE_SHA256='48c57d6699a1a8bd70feec117c6cfc07bd30c0f6d8fe41f7e2f44725e88b34c7'
readonly A71_LINUX_AMD64_ARCHIVE_SHA256='e01476230842164e72b971215365d36358aa26a71310a68ec2dbbfb5de1330e8'
readonly A71_LINUX_ARM64_ARCHIVE_SHA256='4cca7666804f078e28c1198c4a89d3fa740869c872dcc5219abee03c62567326'
readonly A71_AMD64_MANIFEST_SHA256='fee3010908bddcbdd2a2991ef3a6c1b381215232155e8e872b5766e96c06c918'
readonly A71_ARM64_MANIFEST_SHA256='9e48d2c21870218b3cac7e5172b7d5fc62aa22f6f28ffb5671cd93698c888042'
# A72 shipped the same fifteen-asset set as A71 under the same owner, all
# measured from the immutable release 489613157. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A72_RELEASE_ID='489613157'
readonly A72_COMMIT_SHA='f4ba1f0b3969a6f18d08302690ab36c207f0324f'
readonly A72_TREE_SHA='2431fd7282340666da34f8b960d464914c246063'
readonly A72_TAG_OBJECT_SHA='a578aa7005436eaa4aa5aaabdaa1a8470f6213b5'
readonly A72_CHECKSUMS_SHA256='f3680f47744f658025f6ecaa8a0d430a842d2da3fed4aeb1eb49f86c9308741b'
readonly A72_AMD64_ARCHIVE_SHA256='adb6f05bd5fda60489a6049d1d648e3b8ed3f1f1bbf1c791c403d96b2c6c02f5'
readonly A72_ARM64_ARCHIVE_SHA256='2402ca6e61764abb0167bf108e1fbb4b0a2deb974011614999f8d624cd3da4ce'
readonly A72_LINUX_AMD64_ARCHIVE_SHA256='30eee2e8fcae592398f2a5e41e22ba29587c01d53c928a5fb9816211310802f0'
readonly A72_LINUX_ARM64_ARCHIVE_SHA256='d36a6fa0e609b0e14896498fa45f4182ea59ca021fd8fa5abf2a1f78fd8c6fff'
readonly A72_AMD64_MANIFEST_SHA256='667c29a2cfdd3f17326aa37fe03ffc69eedcc9d82db5deec180f7d9dd2b340c7'
readonly A72_ARM64_MANIFEST_SHA256='3ec35fd3c7e3590c3903cfdbb0b192bb1465ebe4abb0a4099d9300181dde9dcf'
# A73 shipped the same fifteen-asset set as A72 under the same owner, all
# measured from the immutable release 490132664. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A73_RELEASE_ID='490132664'
readonly A73_COMMIT_SHA='fa7eb85af6c0f672e0fec3d1de78abb9caf9de8b'
readonly A73_TREE_SHA='ababf1eaf6cd4aaa489acf2be0c92a92d31290d6'
readonly A73_TAG_OBJECT_SHA='1280d5e9df6eb22fe8785687ada923654c82edbe'
readonly A73_CHECKSUMS_SHA256='3949706eb99488edb9b913c15ca0f0fa52c3e5cbb033a8703f87145011ffb8f9'
readonly A73_AMD64_ARCHIVE_SHA256='804470f0457b04bcfdb3109f4d4c95207561c3e61333ab5cd1bd43b52fd51795'
readonly A73_ARM64_ARCHIVE_SHA256='4e33cc0481e1c5ebf237584f5312d05f44d9a3a7e6a73d759326f8ad5f852d84'
readonly A73_LINUX_AMD64_ARCHIVE_SHA256='07cbd60086b6fcd4cf9aad8702b0dfb018c0310a25d11d886dfbfe8e92b41f06'
readonly A73_LINUX_ARM64_ARCHIVE_SHA256='8662ca60feef736b4310488575ef0347ec647a95b84018025c37abe6fd25a62d'
readonly A73_AMD64_MANIFEST_SHA256='c24fc163acdd26a897b0fbdc4a3632565f17aae49a011f1e628427b1abb67570'
readonly A73_ARM64_MANIFEST_SHA256='d8a46477e6d75de477d29fe5be45a78992c86428062782edaac39667266c3b70'
# A74 shipped the same fifteen-asset set as A73 under the same owner, all
# measured from the immutable release 491326834. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A74_RELEASE_ID='491326834'
readonly A74_COMMIT_SHA='41b4c3f8f69323c3d494371b8738cc41642998f1'
readonly A74_TREE_SHA='4cae7d4ed7fcbdd82bfbb9327f62fc50f7e4636b'
readonly A74_TAG_OBJECT_SHA='67a48d44340784d2d3755e49a0f0f5bc93f91b70'
readonly A74_CHECKSUMS_SHA256='3cae22e6376d7697dd60af8e1517e0bd7a1647bef584152b7c0cbd5adfc770a9'
readonly A74_AMD64_ARCHIVE_SHA256='fa97d420c9a761c95f058aab5d8393d6bc6c372201bf42e632043b6a04574539'
readonly A74_ARM64_ARCHIVE_SHA256='e77a0e04d9202d5a938015e47bfa2ca0691cfefcef44845c98ef96db3abf4320'
readonly A74_LINUX_AMD64_ARCHIVE_SHA256='ceab649f0cab2069afefc9f1df142fb0ee9c571f5c41ecf8de2791fea82363a2'
readonly A74_LINUX_ARM64_ARCHIVE_SHA256='46e17b0bfaef0d5e01abedd282e61120c2e33e3b1d1a6ae66f0443238854a786'
readonly A74_AMD64_MANIFEST_SHA256='cf7b016c7f69fda7a1368a20f0c726231fb3c75d05f9848bb1379d03b4d97c96'
readonly A74_ARM64_MANIFEST_SHA256='703ffac22066695cde77eae589890ba88dde6e1e17e2e368046011c8beedcf35'
# A75 shipped the same fifteen-asset set as A74 under the same owner, all
# measured from the immutable release 497818439. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A75_RELEASE_ID='497818439'
readonly A75_COMMIT_SHA='1baa4ddf8125a0bc552b636c0ba87593b3ccbdc9'
readonly A75_TREE_SHA='104ca16195a25f659fc748c8497dfda981b5d9d7'
readonly A75_TAG_OBJECT_SHA='434f7f596ff3b54fda022d01cca88d2686d2cb0e'
readonly A75_CHECKSUMS_SHA256='e42d298cf68891566943b137e0c420f64ac44616b4619eae9dd4f312d9ee1a00'
readonly A75_AMD64_ARCHIVE_SHA256='66745a0785c0fdfbec4668ff8e597bb63a229220eafa9cb8bec246bebc66ed6a'
readonly A75_ARM64_ARCHIVE_SHA256='14d20e2abe80220161a234865249e668c1552766cf0029e09b4883c8209abd48'
readonly A75_LINUX_AMD64_ARCHIVE_SHA256='fadd6c773e0c1909b3494ec44be4ee93a84d33e6d9177fd7bca65abc38198163'
readonly A75_LINUX_ARM64_ARCHIVE_SHA256='d87200e031ce2df9b069947d1641f6e417c44ce034fe9071280e7cd5e8a21162'
readonly A75_AMD64_MANIFEST_SHA256='cf5dd505ec1a72f8b7e9dc2262f83bc5b47e01dcae28a9507e6f8845abc28f9c'
readonly A75_ARM64_MANIFEST_SHA256='bc60389a255d48158cac80f1571c71ec2a9754f959679079e46bf6dffd8f5aef'
# A76 shipped the same fifteen-asset set as A75 under the same owner, all
# measured from the immutable release 499179058. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A76_RELEASE_ID='499179058'
readonly A76_COMMIT_SHA='9bf77f0b33210b82170ac86f0d248969c207e231'
readonly A76_TREE_SHA='f68cbc194cd5c34b9eec6dd302934a189493b9aa'
readonly A76_TAG_OBJECT_SHA='a3a282fdf6190fc0decb387a5a20e8fea17d616f'
readonly A76_CHECKSUMS_SHA256='0fb4ad1ad87e9651b10d89c93ce962f549dde591020ae14dd0cfc037f05aff89'
readonly A76_AMD64_ARCHIVE_SHA256='cbf79c7b25218f8ac30591e3cab44dbf688be73749f78e782d8bb20231e7c6fd'
readonly A76_ARM64_ARCHIVE_SHA256='227ecfab38a3a05d9585ea89e5c02b27e00bad0810615e079ebfa28fe2ec392d'
readonly A76_LINUX_AMD64_ARCHIVE_SHA256='fccc6d6ba712b9507166921c25331d16094bccf90637832c1ab00952b28d0c80'
readonly A76_LINUX_ARM64_ARCHIVE_SHA256='f5135d6af349e65172d731482c9b7f6150c8ba40683db997cad92338a3ed0f89'
readonly A76_AMD64_MANIFEST_SHA256='d64f0400af8845cadbe3dc0573a1c39f4ec7f76743337d7e557157535c6c79c4'
readonly A76_ARM64_MANIFEST_SHA256='7c20200ea351695d797d48c1854b25d2bb141e134c89594ffdcafa580ee4bb78'
readonly A77_REPOSITORY='autopus-ai/autopus-adk' A78_TAG='v0.68.1' A78_VERSION='0.68.1'
# A77 shipped the same fifteen-asset set as A76 under the same owner, all
# measured from the immutable release 499586171. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A77_RELEASE_ID='499586171'
readonly A77_COMMIT_SHA='6626204f139b256f4e997fe4971fa10376abca8d'
readonly A77_TREE_SHA='c2f68264746df636e99b6ece7d54d63db9643f44'
readonly A77_TAG_OBJECT_SHA='fc2cd7ffa40ea5b569d5c5a494adb5d933e5eb37'
readonly A77_CHECKSUMS_SHA256='429a165bfe434291eb6878d96aea2b9dacaf37cabd9e40d277ccb45d83fcc086'
readonly A77_AMD64_ARCHIVE_SHA256='901898164b9ebe5d48821221ec8b9965d648542bef855009b70eb5cdc0b43636'
readonly A77_ARM64_ARCHIVE_SHA256='3b084616d154d4d6faf0358745565a0f2f3e14d1db979530ebbc0cf213a6f365'
readonly A77_LINUX_AMD64_ARCHIVE_SHA256='b3c1839efc52a30073d5a73c9b4d84e953d65045029b18306b9a21f4dbf48f4d'
readonly A77_LINUX_ARM64_ARCHIVE_SHA256='eb894df8f54e55bec9fcf0d1bf51d2bbb59419d0dd4d80b900ea5e98451fc335'
readonly A77_AMD64_MANIFEST_SHA256='1d79c4e0bc997db917f3a7d598137f3d2775c5c37156b3fa32056f71b62dda1e'
readonly A77_ARM64_MANIFEST_SHA256='397d39182e40a006d415257e9a9887fbb026dab0b9ec9897dbd8d4a404f3a078'
