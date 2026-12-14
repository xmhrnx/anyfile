package detect

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/xmhrnx/anyfile/internal/cfb"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// refineZip tells the many ZIP-based formats apart by their members.
func refineZip(p string, r *Result) {
	zr, err := zip.OpenReader(p)
	if err != nil {
		r.note(i18n.Intl("ZIP signature present but the central directory could not be read: {err}", "err", err))
		r.Confidence = 0.7
		return
	}
	defer zr.Close()
	names := map[string]bool{}
	var encrypted int
	for _, f := range zr.File {
		names[f.Name] = true
		if f.Flags&1 != 0 {
			encrypted++
		}
	}
	r.detail("Entries", fmt.Sprint(len(zr.File)))
	if encrypted > 0 {
		r.detail("Encrypted entries", fmt.Sprint(encrypted))
	}
	has := func(n string) bool { return names[n] }
	prefix := func(pfx string) bool {
		for n := range names {
			if strings.HasPrefix(n, pfx) {
				return true
			}
		}
		return false
	}
	mimetype := ""
	if f := find(zr, "mimetype"); f != nil {
		if rc, err := f.Open(); err == nil {
			b, _ := io.ReadAll(io.LimitReader(rc, 200))
			rc.Close()
			mimetype = strings.TrimSpace(string(b))
		}
	}
	set := func(label, ext, mime string, cat Category) { r.set(label, ext, mime, cat, 0.98, SrcStructure) }
	switch {
	case has("[Content_Types].xml") && prefix("word/"):
		set("Word document (OOXML)", "docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", CatDocument)
		if has("word/vbaProject.bin") {
			set("Word macro-enabled document", "docm", "application/vnd.ms-word.document.macroEnabled.12", CatDocument)
		}
	case has("[Content_Types].xml") && prefix("xl/"):
		set("Excel workbook (OOXML)", "xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", CatSpreadsheet)
		if has("xl/vbaProject.bin") {
			set("Excel macro-enabled workbook", "xlsm", "application/vnd.ms-excel.sheet.macroEnabled.12", CatSpreadsheet)
		}
		if has("xl/workbook.bin") {
			set("Excel binary workbook", "xlsb", "application/vnd.ms-excel.sheet.binary.macroEnabled.12", CatSpreadsheet)
		}
	case has("[Content_Types].xml") && prefix("ppt/"):
		set("PowerPoint presentation (OOXML)", "pptx", "application/vnd.openxmlformats-officedocument.presentationml.presentation", CatPresentation)
	case has("[Content_Types].xml") && prefix("visio/"):
		set("Visio drawing (OOXML)", "vsdx", "application/vnd.ms-visio.drawing", CatDocument)
	case has("[Content_Types].xml") && has("AppxManifest.xml"):
		set("Windows app package (MSIX/AppX)", "msix", "application/msix", CatArchive)
	case has("[Content_Types].xml") && has("extension.vsixmanifest"):
		set("Visual Studio extension", "vsix", "application/vsix", CatArchive)
	case has("[Content_Types].xml") && prefix("3D/"):
		set("3D Manufacturing Format", "3mf", "model/3mf", CatData)
	case has("[Content_Types].xml") && hasSuffix(names, ".nuspec"):
		set("NuGet package", "nupkg", "application/octet-stream", CatArchive)
	case has("[Content_Types].xml") && prefix("Documents/") || has("FixedDocSeq.fdseq"):
		set("XPS document", "xps", "application/vnd.ms-xpsdocument", CatDocument)
	case mimetype == "application/epub+zip":
		set("EPUB e-book", "epub", mimetype, CatDocument)
	case strings.HasPrefix(mimetype, "application/vnd.oasis.opendocument."):
		kind := strings.TrimPrefix(mimetype, "application/vnd.oasis.opendocument.")
		switch {
		case strings.HasPrefix(kind, "text"):
			set("OpenDocument text", "odt", mimetype, CatDocument)
		case strings.HasPrefix(kind, "spreadsheet"):
			set("OpenDocument spreadsheet", "ods", mimetype, CatSpreadsheet)
		case strings.HasPrefix(kind, "presentation"):
			set("OpenDocument presentation", "odp", mimetype, CatPresentation)
		case strings.HasPrefix(kind, "graphics"):
			set("OpenDocument drawing", "odg", mimetype, CatImage)
		default:
			set("OpenDocument file", "od"+string(kind[0]), mimetype, CatDocument)
		}
	case strings.HasPrefix(mimetype, "application/vnd.sun.xml."):
		set("OpenOffice.org 1.x document", "sxw", mimetype, CatDocument)
	case mimetype != "" && strings.Contains(mimetype, "krita"):
		set("Krita image", "kra", mimetype, CatImage)
	case mimetype == "image/openraster":
		set("OpenRaster image", "ora", mimetype, CatImage)
	case has("AndroidManifest.xml") && has("classes.dex"):
		set("Android application (APK)", "apk", "application/vnd.android.package-archive", CatExecutable)
	case has("AndroidManifest.xml") || prefix("base/manifest/"):
		set("Android app bundle", "aab", "application/octet-stream", CatExecutable)
	case prefix("Payload/") && hasSuffix(names, ".app/Info.plist"):
		set("iOS application (IPA)", "ipa", "application/octet-stream", CatExecutable)
	case has("META-INF/MANIFEST.MF") && hasSuffix(names, ".class"):
		set("Java archive (JAR)", "jar", "application/java-archive", CatExecutable)
		if prefix("WEB-INF/") {
			set("Java web archive (WAR)", "war", "application/java-archive", CatArchive)
		}
	case has("META-INF/MANIFEST.MF"):
		set("Java archive (JAR)", "jar", "application/java-archive", CatArchive)
	case has("manifest.json") && (has("background.js") || prefix("_locales/")) || has("install.rdf"):
		set("Browser extension", "xpi", "application/x-xpinstall", CatArchive)
	case prefix("") && hasSuffix(names, ".dist-info/WHEEL"):
		set("Python wheel", "whl", "application/zip", CatArchive)
	case has("doc.kml"):
		set("Google Earth KMZ", "kmz", "application/vnd.google-earth.kmz", CatData)
	case has("Contents/Info.plist") || prefix("Sketch/"):
		set("Application bundle archive", "zip", "application/zip", CatArchive)
	case has("document.json") && has("meta.json") && prefix("pages/"):
		set("Sketch document", "sketch", "application/zip", CatImage)
	case has("Thumbnails/thumbnail.png") && has("content.xml"):
		set("OpenDocument file", "odt", "application/vnd.oasis.opendocument.text", CatDocument)
	case has("_rels/.rels") && has("[Content_Types].xml"):
		set("Open Packaging Conventions package", "zip", "application/zip", CatArchive)
	default:
		r.Confidence = 0.95
		r.Source = SrcStructure
	}
}

func find(zr *zip.ReadCloser, name string) *zip.File {
	for _, f := range zr.File {
		if f.Name == name {
			return f
		}
	}
	return nil
}

func hasSuffix(names map[string]bool, sfx string) bool {
	for n := range names {
		if strings.HasSuffix(n, sfx) {
			return true
		}
	}
	return false
}

// refineOLE classifies compound files by their streams and CLSID.
func refineOLE(p string, r *Result) {
	f, err := os.Open(p)
	if err != nil {
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	c, err := cfb.Open(f, st.Size())
	if err != nil {
		r.note(i18n.Intl("Compound file header found but unreadable: {err}", "err", err))
		return
	}
	r.detail("Streams", fmt.Sprint(len(c.Entries())))
	clsid := fmt.Sprintf("%X", c.Root().CLSID)
	has := func(n string) bool { return c.Find(n) != nil }
	set := func(label, ext, mime string, cat Category) { r.set(label, ext, mime, cat, 0.97, SrcStructure) }
	encrypted := has("EncryptedPackage")
	switch {
	case encrypted:
		set("Encrypted Office document", "docx", "application/octet-stream", CatEncrypted)
		r.note(i18n.Intl("This is a password-protected Office file (OOXML inside an encrypted OLE container)."))
	case has("WordDocument"):
		set("Word 97-2003 document", "doc", "application/msword", CatDocument)
	case has("Workbook") || has("Book"):
		set("Excel 97-2003 workbook", "xls", "application/vnd.ms-excel", CatSpreadsheet)
	case has("PowerPoint Document"):
		set("PowerPoint 97-2003 presentation", "ppt", "application/vnd.ms-powerpoint", CatPresentation)
	case has("VisioDocument"):
		set("Visio drawing", "vsd", "application/vnd.visio", CatDocument)
	case has("__properties_version1.0") || hasPrefixEntry(c, "__substg1.0_"):
		set("Outlook message", "msg", "application/vnd.ms-outlook", CatEmail)
	case strings.HasPrefix(clsid, "84100C00") || strings.HasPrefix(clsid, "86100C00") || has("!_StringPool"):
		set("Windows Installer package", "msi", "application/x-msi", CatExecutable)
		if strings.HasPrefix(clsid, "86100C00") {
			set("Windows Installer patch", "msp", "application/octet-stream", CatExecutable)
		}
	case has("Catalog") && hasPrefixEntry(c, "256_"):
		set("Windows thumbnail cache", "db", "application/octet-stream", CatDatabase)
	case has("Ole10Native") || has("\x01Ole10Native"):
		set("OLE packaged object", "bin", "application/octet-stream", CatArchive)
	case has("Contents") && has("\x01CompObj"):
		set("OLE embedded object", "bin", "application/octet-stream", CatArchive)
	case has("PerfectOffice_MAIN"):
		set("WordPerfect document", "wpd", "application/vnd.wordperfect", CatDocument)
	case has("Quill"):
		set("Publisher document", "pub", "application/x-mspublisher", CatDocument)
	default:
		r.Confidence = 0.8
	}
}

func hasPrefixEntry(c *cfb.File, pfx string) bool {
	for _, e := range c.Entries() {
		if strings.HasPrefix(e.Name, pfx) {
			return true
		}
	}
	return false
}
