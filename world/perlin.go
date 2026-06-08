package world

// func GenerateWorld(width, depth int, scale, amplitude float32) []float32 {
// 	p := perlin.NewPerlin(2, 2, 3, 42)

// 	vertices := []float32{}

// 	for z := 0; z < depth; z++ {
// 		for x := 0; x < width; x++ {
// 			posX := float32(x) - float32(width)/2
// 			posZ := float32(z) - float32(depth)/2

// 			noiseX := float64(x) * float64(scale)
// 			noiseZ := float64(z) * float64(scale)
// 			height := float32(p.Noise2D(noiseX, noiseZ)) * amplitude

// 			u := float32(x) / float32(width-1)
// 			v := float32(z) / float32(depth-1)

// 			vertices = append(vertices, posX, height, posZ, u, v)
// 		}
// 	}

// 	return vertices
// }

// func GenerateTerrainIndices(width, depth int) []uint32 {
// 	indices := []uint32{}

// 	for z := 0; z < depth-1; z++ {
// 		for x := 0; x < width-1; x++ {
// 			// Indices des 4 coins du quad
// 			topLeft := uint32(z*width + x)
// 			topRight := topLeft + 1
// 			bottomLeft := uint32((z+1)*width + x)
// 			bottomRight := bottomLeft + 1

// 			// Triangle 1
// 			indices = append(indices, topLeft, bottomLeft, topRight)
// 			// Triangle 2
// 			indices = append(indices, topRight, bottomLeft, bottomRight)
// 		}
// 	}

// 	return indices
// }
