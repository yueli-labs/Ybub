import AppKit

// Regenerate the checked-in PNGs from the same SVG that the desktop header displays.
let root = URL(fileURLWithPath: #filePath)
    .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()
let source = try Data(contentsOf: root.appendingPathComponent("frontend/src/assets/ybub.svg"))

func writePNG(_ svg: Data, to path: String) throws {
    guard let image = NSImage(data: svg),
          let tiff = image.tiffRepresentation,
          let bitmap = NSBitmapImageRep(data: tiff),
          let png = bitmap.representation(using: .png, properties: [:]) else {
        throw CocoaError(.fileReadCorruptFile)
    }
    try png.write(to: root.appendingPathComponent(path), options: .atomic)
}

try writePNG(source, to: "build/appicon.png")

// AppKit supplies the menu bar colour. Only the alpha silhouette is significant.
let document = try XMLDocument(data: source)
guard let mark = try document.nodes(forXPath: "//*[@id='mark']").first as? XMLElement else {
    throw CocoaError(.fileReadCorruptFile)
}
for case let path as XMLElement in mark.children ?? [] {
    path.attribute(forName: "fill")?.stringValue = "#000"
}
let template = """
    <svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="17 23 92 92">
      \(mark.xmlString)
    </svg>
    """
try writePNG(Data(template.utf8), to: "build/darwin/tray.png")
