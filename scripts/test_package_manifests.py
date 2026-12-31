"""Check release package metadata without network or package manager access."""
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import tarfile
import tempfile
import unittest
import zipfile

spec = importlib.util.spec_from_file_location("package_manifests", Path(__file__).with_name("package-manifests.py"))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class PackageManifestsTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.assets = self.root / "assets"
        self.assets.mkdir()
        self.windows = self.assets / "utuimp_windows_amd64.zip"
        self.linux = self.assets / "utuimp_linux_amd64.tar.gz"
        notices = ("LICENSE-librespot", "NOTICE-librespot.html")
        with zipfile.ZipFile(self.windows, "w") as archive:
            for name in ("utuimp.exe", "utuimp-librespot.exe", *notices):
                archive.writestr(name, name)
        with tarfile.open(self.linux, "w:gz") as archive:
            for name in ("utuimp", "utuimp-librespot", *notices):
                data = name.encode()
                member = tarfile.TarInfo(name)
                member.size = len(data)
                member.mode = 0o755
                archive.addfile(member, io.BytesIO(data))
        self.write_checksums()
        self.output = self.root / "output"

    def write_checksums(self):
        sums = [f"{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}"
                for path in (self.linux, self.windows)]
        (self.assets / "checksums.txt").write_text("\n".join(sums))

    def test_generates_installable_metadata(self):
        module.generate("v5.0.0", self.assets, self.output)
        with zipfile.ZipFile(self.output / "packaging.zip") as archive:
            prefix = "winget/manifests/t/tphx37/utuimp/5.0.0/tphx37.utuimp"
            manifests = {}
            for suffix, kind in (("", "version"), (".installer", "installer"), (".locale.en-US", "defaultLocale")):
                header, body = archive.read(f"{prefix}{suffix}.yaml").decode().split("\n\n", 1)
                self.assertEqual(header, f"# yaml-language-server: $schema=https://aka.ms/winget-manifest.{kind.lower()}.1.28.0.schema.json")
                manifests[kind] = json.loads(body)
                self.assertEqual(manifests[kind]["ManifestType"], kind)
                self.assertEqual(manifests[kind]["ManifestVersion"], "1.28.0")
                self.assertEqual(manifests[kind]["PackageVersion"], "5.0.0")
            self.assertEqual(manifests["defaultLocale"]["PrivacyUrl"],
                             "https://github.com/tphx37/utuimp/blob/main/PRIVACY.md")
            manifest = manifests["installer"]
            self.assertEqual(manifest["NestedInstallerType"], "portable")
            self.assertEqual(manifest["NestedInstallerFiles"][0]["RelativeFilePath"], "utuimp.exe")
            digest = hashlib.sha256((self.assets / "utuimp_windows_amd64.zip").read_bytes()).hexdigest().upper()
            self.assertEqual(manifest["Installers"][0]["InstallerSha256"], digest)
            self.assertIn("/v5.0.0/", manifest["Installers"][0]["InstallerUrl"])
            self.assertIn("aur/utuimp-bin/.SRCINFO", archive.namelist())
        self.assertIn("pkgver=5.0.0", (self.output / "aur/utuimp-bin/PKGBUILD").read_text())

    def test_rejects_bundle_without_license_notices(self):
        with zipfile.ZipFile(self.windows, "w") as archive:
            archive.writestr("utuimp-librespot.exe", b"fixture")
        self.write_checksums()
        with self.assertRaisesRegex(ValueError, "missing bundled files.*LICENSE-librespot"):
            module.generate("v5.0.0", self.assets, self.output)
        self.assertFalse(self.output.exists())

    def test_rejects_tampered_archive(self):
        (self.assets / "utuimp_windows_amd64.zip").write_bytes(b"changed")
        with self.assertRaisesRegex(ValueError, "checksum mismatch"):
            module.generate("v4.1.0", self.assets, self.output)
        self.assertFalse(self.output.exists())

    def test_rejects_unsafe_or_prerelease_tag(self):
        for tag in ("v4.1.0-rc1", "../4.1.0", "v4.1.0;command"):
            with self.assertRaises(ValueError):
                module.generate(tag, self.assets, self.output)


if __name__ == "__main__":
    unittest.main()
