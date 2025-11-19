package template

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

func (e *Engine) processImages(content string, data map[string]any) (string, error) {
	rand.Seed(time.Now().UnixNano())

	var lastErr error

	content = e.patterns.Image.ReplaceAllStringFunc(content, func(match string) string {
		submatches := e.patterns.Image.FindStringSubmatch(match)
		key := submatches[1]
		paramsStr := ""

		if len(submatches) > 2 {
			paramsStr = strings.TrimSpace(submatches[2])
		}

		val, ok := e.evaluator.GetValue(key, data)
		if !ok || val == nil {
			return ""
		}

		base64Str, ok := val.(string)
		if !ok {
			return fmt.Sprintf("<!-- Image Error: Data for '%s' is not string -->", key)
		}

		width, height := 200, 200
		if paramsStr != "" {
			dims := strings.Fields(paramsStr)
			if len(dims) >= 1 {
				if w, err := strconv.Atoi(dims[0]); err == nil {
					width = w
				}
			}
			if len(dims) >= 2 {
				if h, err := strconv.Atoi(dims[1]); err == nil {
					height = h
				}
			} else {
				height = width
			}
		}

		rId, err := e.docWriter.AddImage(base64Str)
		if err != nil {
			lastErr = err
			return ""
		}

		uniqueDocPrId := rand.Intn(1000000000) + 1
		uniqueName := fmt.Sprintf("Picture %d", uniqueDocPrId)

		emuWidth := width * 9525
		emuHeight := height * 9525

		drawingXML := createDrawingXML(rId, uniqueDocPrId, uniqueName, emuWidth, emuHeight)

		return fmt.Sprintf("</w:t></w:r>%s<w:r><w:t xml:space=\"preserve\">", drawingXML)
	})

	return content, lastErr
}

func createDrawingXML(rId string, docPrId int, docName string, cx, cy int) string {
	return fmt.Sprintf(`<w:r>
		<w:drawing>
			<wp:inline distT="0" distB="0" distL="0" distR="0">
				<wp:extent cx="%d" cy="%d"/>
				<wp:effectExtent l="0" t="0" r="0" b="0"/>
				<wp:docPr id="%d" name="%s"/>
				<wp:cNvGraphicFramePr>
					<a:graphicFrameLocks xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" noChangeAspect="1"/>
				</wp:cNvGraphicFramePr>
				<a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">
					<a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">
						<pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture">
							<pic:nvPicPr>
								<pic:cNvPr id="0" name="%s"/>
								<pic:cNvPicPr/>
							</pic:nvPicPr>
							<pic:blipFill>
								<a:blip r:embed="%s" cstate="print"/>
								<a:stretch>
									<a:fillRect/>
								</a:stretch>
							</pic:blipFill>
							<pic:spPr>
								<a:xfrm>
									<a:off x="0" y="0"/>
									<a:ext cx="%d" cy="%d"/>
								</a:xfrm>
								<a:prstGeom prst="rect">
									<a:avLst/>
								</a:prstGeom>
							</pic:spPr>
						</pic:pic>
					</a:graphicData>
				</a:graphic>
			</wp:inline>
		</w:drawing>
	</w:r>`,
		cx, cy,
		docPrId, docName,
		docName,
		rId,
		cx, cy)
}
