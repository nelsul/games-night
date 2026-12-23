import Metal
import UIKit

extension Folia {
	/// The characters the street writes on arches and over heads, drawn once into a texture: white with a
	/// dark outline, heavy and round.
	final class GlyphAtlas {
		static let characters = Array("0123456789.×÷+!")
		private static let cell = CGSize(width: 96, height: 128)

		let texture: MTLTexture
		/// Each character's place in the texture (x, y, width, height in 0...1) and its width for a height of 1.
		private(set) var glyphs: [Character: (uv: SIMD4<Float>, width: Float)] = [:]

		init?(device: MTLDevice) {
			let count = GlyphAtlas.characters.count
			let cell = GlyphAtlas.cell
			let width = 1024
			let perRow = width / Int(cell.width)
			let rowsNeeded = (count + perRow - 1) / perRow
			let height = Int(cell.height) * rowsNeeded
			guard let ctx = CGContext(data: nil, width: width, height: height, bitsPerComponent: 8, bytesPerRow: width * 4,
				space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue) else { return nil }
			// UIKit draws from the top: flip the context so the texture's first row is the image's top.
			ctx.translateBy(x: 0, y: CGFloat(height))
			ctx.scaleBy(x: 1, y: -1)
			UIGraphicsPushContext(ctx)
			let base = UIFont.systemFont(ofSize: 96, weight: .black)
			let font = base.fontDescriptor.withDesign(.rounded).map { UIFont(descriptor: $0, size: 96) } ?? base
			for (i, ch) in GlyphAtlas.characters.enumerated() {
				let origin = CGPoint(x: CGFloat(i % perRow) * cell.width, y: CGFloat(i / perRow) * cell.height)
				let text = String(ch) as NSString
				let size = text.size(withAttributes: [.font: font])
				let at = CGPoint(x: origin.x + (cell.width - size.width) / 2, y: origin.y + (cell.height - size.height) / 2)
				// The outline first, wide and dark, then the white glyph over it.
				text.draw(at: at, withAttributes: [.font: font, .strokeColor: UIColor(white: 0.04, alpha: 1), .strokeWidth: 14, .foregroundColor: UIColor.clear])
				text.draw(at: at, withAttributes: [.font: font, .foregroundColor: UIColor.white])
				let pad: CGFloat = 9
				let w = min(cell.width, size.width + pad * 2)
				glyphs[ch] = (
					SIMD4(Float((origin.x + (cell.width - w) / 2) / CGFloat(width)), Float(origin.y / CGFloat(height)), Float(w / CGFloat(width)), Float(cell.height / CGFloat(height))),
					Float(w / cell.height))
			}
			UIGraphicsPopContext()
			let descriptor = MTLTextureDescriptor.texture2DDescriptor(pixelFormat: .rgba8Unorm, width: width, height: height, mipmapped: false)
			guard let data = ctx.data, let texture = device.makeTexture(descriptor: descriptor) else { return nil }
			texture.replace(region: MTLRegionMake2D(0, 0, width, height), mipmapLevel: 0, withBytes: data, bytesPerRow: width * 4)
			self.texture = texture
		}
	}
}
