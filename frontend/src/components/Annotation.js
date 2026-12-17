import React, { useEffect, useRef, useState } from 'react';
import "./Annotation.css"
import {
  Box,
  Typography,
  Slider,
  TextField,
  Chip,
  IconButton,
  Button,
  Stack
} from "@mui/material";
import { styled } from '@mui/material/styles';
import CloseIcon from "@mui/icons-material/Close";
import DeleteIcon from "@mui/icons-material/Delete";
import OpenSeadragon from 'openseadragon';
import { createOSDAnnotator } from '@annotorious/openseadragon';
import '@annotorious/openseadragon/annotorious-openseadragon.css';
import { ANNOTATION_TYPE_COMMENT, ANNOTATION_TYPE_TAG, API_ADDRESS, CAMPAIGN_ADDRESS, HOME_ADDRESS, NormalizeTileArray } from '../common';

const VisuallyHiddenInput = styled('input')({
  clip: 'rect(0 0 0 0)',
  clipPath: 'inset(50%)',
  height: 1,
  overflow: 'hidden',
  position: 'absolute',
  bottom: 0,
  left: 0,
  whiteSpace: 'nowrap',
  width: 1,
});

const CommonLabels = ["Crack", "Corrosion", "Spalling", "Label 4", "Label 5"];

const ExtraLabels = ["Extra Label 1", "Extra Label 2", "Extra Label 3"]

const SCALES_BG_NO_BG = 0
const SCALES_BG_DARK = 1
const SCALES_BG_LIGHT = 2

const Annotation = ({ setScreenAddress, selectedCampaignName, tileSources, debugMode, setDebugMode, singleDziMode }) => {
  console.log({ setScreenAddress, selectedCampaignName, tileSources, debugMode, setDebugMode, singleDziMode })

  const [annotoriousInstance, setAnnotoriousInstance] = useState(null);
  const [viewerInstance, setViewerInstance] = useState(null);
  const [zoomValue, setZoomValue] = useState(1);
  const [minZoomValue, setMinZoomValue] = useState(1);
  const [maxZoomValue, setMaxZoomValue] = useState(1);
  const [xValue, setXValue] = useState(0);
  const [minXValue, setMinXValue] = useState(1);
  const [maxXValue, setMaxXValue] = useState(1);
  const [yValue, setYValue] = useState(0);
  const [minYValue, setMinYValue] = useState(1);
  const [maxYValue, setMaxYValue] = useState(1);
  const [buffAnnotation, setBuffAnnotation] = useState(null);
  const [drawingMode, setDrawingMode] = useState(false);
  const [showScales, setShowScales] = useState(true);
  const [scalesBackground, setScalesBackground] = useState(SCALES_BG_NO_BG);
  const [floatingDivPosition, setFloatingDivPosition] = useState(null);
  const [comment, setComment] = useState("");
  const [newTag, setNewTag] = useState("");
  const [jsonData, setJsonData] = useState(null);
  const [pixelByUnitRatio, setPixelByUnitRatio] = useState(1);

  const viewerDivRef = useRef(null);
  const osdViewerRef = useRef(null);
  const showScalesRef = useRef(showScales);
  const scalesBackgroundRef = useRef(scalesBackground);

  useEffect(() => {
    setPixelByUnitRatio(tileSources[0].dzi_info.pixel_by_unit_ratio)
    console.log(tileSources[0].dzi_info);
  }, [tileSources])

  useEffect(() => {
    showScalesRef.current = showScales;
  }, [showScales]);

  useEffect(() => {
    scalesBackgroundRef.current = scalesBackground;
  }, [scalesBackground]);

  useEffect(() => {
    if (osdViewerRef.current) {
      updateScaleRulers(osdViewerRef.current);
    }
  }, [showScales, scalesBackground]);

  useEffect(() => {
    // Initialize OpenSeadragon viewer
    const horizontalGap = 0.2;
    const verticalGap = 0.2;
    const tileWidth = 1; // display width for every tile in image coordinates

    // 0) Normalisation for decimal row and col values
    const normalizeTileArray = NormalizeTileArray(tileSources)

    // 1) Prepare tiles with computed tileHeight
    const tiles = normalizeTileArray.map((ts) => {
      const info = ts.dzi_info;
      const aspect = (info.height && info.width) ? (info.height / info.width) : 1;
      const tileHeight = tileWidth * aspect;
      return { raw: ts, info, tileHeight };
    });

    // 2) find row range (supporting non-zero start rows)
    const rowVals = tiles.map(t => t.info.row_val);
    const minRow = Math.min(...rowVals);
    const maxRow = Math.max(...rowVals);
    const rowCount = maxRow - minRow + 1;

    // 3) bucket into rows array-of-arrays
    const rows = Array.from({ length: rowCount }, () => []);
    tiles.forEach(t => {
      const rowIndex = t.info.row_val - minRow; // normalize to 0..rowCount-1
      rows[rowIndex].push(t);
    });

    // 4) compute max height per row
    const rowMaxHeights = rows.map(row => {
      if (row.length === 0) return 0;
      return Math.max(...row.map(t => t.tileHeight));
    });

    // 5) compute average of non-empty rows to use for empty rows
    const nonEmptyHeights = rowMaxHeights.filter(h => h > 0);
    const avgHeight = nonEmptyHeights.length > 0
      ? nonEmptyHeights.reduce((a, b) => a + b, 0) / nonEmptyHeights.length
      : tileWidth; // fallback if all rows empty

    const normalizedRowHeights = rowMaxHeights.map(h => (h > 0 ? h : avgHeight));

    // 6) compute cumulative Y offset for each row
    const rowYPositions = new Array(rowCount);
    let yAccum = 0;
    for (let r = 0; r < rowCount; r++) {
      rowYPositions[r] = yAccum;
      // next start = current row height + gap
      yAccum += normalizedRowHeights[r] + verticalGap;
    }

    // 7) build tileSourcesArray
    const tileSourcesArray = []
    rows.forEach((row, r) => {
      const rowY = rowYPositions[r];
      row.forEach((t) => {
        // x computed from column index (col_val)
        const x_pos = (singleDziMode ? 0 : t.info.col_val) * (tileWidth + horizontalGap);
        tileSourcesArray.push({
          tileSource: `${API_ADDRESS}/dzi_output/${selectedCampaignName}${t.info.dzi_image}`,
          x: x_pos,
          y: rowY,
          width: tileWidth
        });
      });
    
    });

    const viewer = OpenSeadragon({
      id: 'openseadragon-viewer',
      prefixUrl: 'https://cdnjs.cloudflare.com/ajax/libs/openseadragon/4.0.0/images/',
      tileSources: tileSourcesArray,
      zoomPerClick: 1.0,
      showNavigator: true,
      showNavigationControl: true,
      constrainDuringPan: true,
      visibilityRatio: 0.0
    });
    osdViewerRef.current = viewer;
    setZoomValue(parseFloat(viewer.viewport.getZoom().toFixed(2)));
    setMinZoomValue(parseFloat(viewer.viewport.getMinZoom().toFixed(2)));
    setMaxZoomValue(parseFloat(viewer.viewport.getMaxZoom().toFixed(2)));

    viewer.addHandler("animation", () => updateScaleRulers(viewer));
    viewer.addHandler("animation-finish", () => updateScaleRulers(viewer));
    viewer.addHandler("open", () => {
      updateScaleRulers(viewer);
    });

    const tooltip = document.getElementById('coord-tooltip');

    // Wait for the viewer to be open before attaching events
    viewer.addOnceHandler('open', () => {
      const canvas = viewer.canvas; // underlying DOM element for mouse events

      const onMouseMove = (event) => {
        const rect = canvas.getBoundingClientRect();
        const x = event.clientX - rect.left;
        const y = event.clientY - rect.top;

        const webPoint = new OpenSeadragon.Point(x, y);
        const viewportPoint = viewer.viewport.pointFromPixel(webPoint);
        const imagePoint = viewer.viewport.viewportToImageCoordinates(viewportPoint);

        const imageSize = viewer.world.getItemAt(0).getContentSize();
        const invertedY = imageSize.y - imagePoint.y;
        if (tooltip) {
          if (imagePoint.x < 0 || imagePoint.x > imageSize.x || invertedY < 0 || invertedY > imageSize.y) {
            tooltip.style.display = 'none';
          } else {
            const unitValues = PixelToUnitsHover(imagePoint.x, invertedY);
            tooltip.style.left = `${x + 10}px`;
            tooltip.style.top = `${y + 10}px`;
            tooltip.innerText = `X: ${unitValues.x.toFixed(3)}, Y: ${unitValues.y.toFixed(3)}`;
            tooltip.style.display = 'block';
          }
        }
      };

      const onMouseLeave = () => {
        if (tooltip) {
          tooltip.style.display = 'none';
        }
      };

      canvas.addEventListener('mousemove', onMouseMove);
      canvas.addEventListener('mouseleave', onMouseLeave);

      // Cleanup
      return () => {
        canvas.removeEventListener('mousemove', onMouseMove);
        canvas.removeEventListener('mouseleave', onMouseLeave);
      };
    });

    setViewerInstance(viewer);

    // Initialize Annotorious plugin for OpenSeadragon
    const annotorious = createOSDAnnotator(viewer, {
      drawingEnabled: drawingMode,
      userSelectAction: "EDIT",
      style: {
        fill: 'green',
        fillOpacity: 0.10
      }
    });
    setAnnotoriousInstance(annotorious);

    // Set the default drawing tool (optional)
    annotorious.setDrawingTool('rectangle');

    // Add event listeners for annotation events
    annotorious.on('createAnnotation', (annotation) => {
      positionFloatingDiv(annotation, viewer);
    });

    annotorious.on('viewportIntersect', (annotations) => {
      const seleAnno = annotorious.getSelected();
      if (seleAnno !== undefined && seleAnno.length > 0) {
        positionFloatingDiv(seleAnno[0], viewer);
      }

      const zoom = viewer.viewport.getZoom();
      const center = viewer.viewport.viewportToImageCoordinates(viewer.viewport.getCenter());

      const imageHeight = viewer.world.getItemAt(0).getContentSize().y;
      const invertedY = imageHeight - center.y; // ⬅️ Flip Y-axis

      setZoomValue(parseFloat(zoom.toFixed(2)));
      setXValue(PixelToUnitsOld(center.x));
      setYValue(PixelToUnitsOld(invertedY)); // ⬅️ Use flipped Y
    });

    annotorious.on('deleteAnnotation', (deletedAnnotation) => {
      setBuffAnnotation(null);
    });

    annotorious.on('selectionChanged', (annotations) => {
      if (annotations.length > 0) {
        const annotation = annotations[0];
        setBuffAnnotation(JSON.parse(JSON.stringify(annotation)));
        positionFloatingDiv(annotation, viewer); // Position the floating div
      } else {
        setFloatingDivPosition(null); // Hide the floating div
        setBuffAnnotation(null);
      }
    });

    // Cleanup when component unmounts
    return () => {
      annotorious.destroy();
      viewer.destroy();
      osdViewerRef.current = null;
    };
  }, []);

  useEffect(() => {
    if (viewerInstance !== null) {
      setMinZoomValue(parseFloat(viewerInstance.viewport.getMinZoom().toFixed(2)));
      setMaxZoomValue(parseFloat(viewerInstance.viewport.getMaxZoom().toFixed(2)));

      const item = viewerInstance.world.getItemAt(0);
      if (item !== null && item !== undefined) {
        const imageWidth = item.source.dimensions.x;
        const imageHeight = item.source.dimensions.y;

        // Get current viewport size in image coordinates
        const topLeft = viewerInstance.viewport.viewportToImageCoordinates(
          viewerInstance.viewport.getBounds().getTopLeft()
        );
        const bottomRight = viewerInstance.viewport.viewportToImageCoordinates(
          viewerInstance.viewport.getBounds().getBottomRight()
        );

        const viewportWidthInImageCoords = bottomRight.x - topLeft.x;
        const viewportHeightInImageCoords = bottomRight.y - topLeft.y;

        const halfWidth = viewportWidthInImageCoords / 2;
        const halfHeight = viewportHeightInImageCoords / 2;

        // Calculate pan bounds: allow centering viewport slightly beyond image edges
        const minX = 0 - halfWidth;
        const maxX = imageWidth + halfWidth;
        const minY = 0 - halfHeight;
        const maxY = imageHeight + halfHeight;

        setMinXValue(PixelToUnitsOld(minX));
        setMaxXValue(PixelToUnitsOld(maxX));
        setMinYValue(PixelToUnitsOld(minY));
        setMaxYValue(PixelToUnitsOld(maxY));
      }
    }
  }, [zoomValue]);

  const PixelToUnitsHover = (x, y) => {
    const streams = tileSources[0].dzi_info.single_frame_info;
    const frameLengths = tileSources[0].dzi_info.frame_lengths;
    const isOffset = tileSources[0].dzi_info.dzi_meta_data === 3;
    let streamIndex = 0;
    let xVal = 0
    let yVal = 0

    if (tileSources[0].dzi_info.direction == 0) {
      let accumulatedWidth = 0;

      for (let i = 0; i < streams.length; i++) {
        if (x < accumulatedWidth + streams[i].frame_width) {
          streamIndex = i;
          break;
        }
        accumulatedWidth += streams[i].frame_width;
      }

      const frame = streams[streamIndex];
      const frameLength = isOffset
        ? tileSources[0].dzi_info.frame_lengths[0]
        : tileSources[0].dzi_info.frame_lengths[streamIndex];

      const offset = isOffset
        ? tileSources[0].dzi_info.offset_values[streamIndex]
        : 0;

      xVal = (x - accumulatedWidth) * (frameLength / frame.frame_width);
      yVal = y * frameLength / frame.frame_height - offset;

    } else {
      let accumulatedHeight = 0;

      for (let i = 0; i < streams.length; i++) {
        if (y < accumulatedHeight + streams[i].frame_height) {
          streamIndex = i;
          break;
        }
        accumulatedHeight += streams[i].frame_height;
      }

      const frame = streams[streamIndex];
      const frameLength = isOffset
        ? tileSources[0].dzi_info.frame_lengths[0]
        : tileSources[0].dzi_info.frame_lengths[streamIndex];

      const offset = isOffset
        ? tileSources[0].dzi_info.offset_values[streamIndex]
        : 0;

      xVal = x * frameLength / frame.frame_width - offset;
      yVal = (y - accumulatedHeight) * (frameLength / frame.frame_height);
    }

    return {
      x: xVal,
      y: yVal,
    };
  };

  const PixelToUnitsOld = (pixels) => {
    let val = tileSources[0].dzi_info.single_frame_info[0].frame_height
    if (tileSources[0].dzi_info.direction == 1) {
      val = tileSources[0].dzi_info.single_frame_info[0].frame_width
    }
    return (
      pixels *
      tileSources[0].dzi_info.frame_lengths[0] /
      val
    );
  };

  const UnitToPixelsOld = (units) => {
    let val = tileSources[0].dzi_info.single_frame_info[0].frame_height
    if (tileSources[0].dzi_info.direction == 1) {
      val = tileSources[0].dzi_info.single_frame_info[0].frame_width
    }
    return (
      units *
      val /
      tileSources[0].dzi_info.frame_lengths[0]
    );
  };

  const PixelToUnits = (pixels, frameLength, frameMeasure, offset) => {
    return pixels * frameLength / frameMeasure - offset;
  }

  const UnitToPixels = (units, frameLength, frameMeasure, offset) => {
    return (units + offset) * frameMeasure / frameLength;
  }

  const niceNumber = (value) => {
    const exponent = Math.floor(Math.log10(value));
    const fraction = value / Math.pow(10, exponent);

    let niceFraction;

    if (fraction <= 1) niceFraction = 1;
    else if (fraction <= 2) niceFraction = 2;
    else if (fraction <= 5) niceFraction = 5;
    else niceFraction = 10;

    return niceFraction * Math.pow(10, exponent);
  }

  const updateScaleRulers = (viewer) => {
    if (tileSources[0].dzi_info.direction == 1) {
      updateHorizontalScale(viewer);
    } else {
      updateVerticalScale(viewer);
    }
  }

  const updateHorizontalScale = (viewer) => {
    const rulerContainer = document.getElementById("x-ruler");
    rulerContainer.innerHTML = "";

    if (!showScalesRef.current) return;
    if (scalesBackgroundRef.current === undefined || scalesBackgroundRef.current === null) return;
    const scalesBg = scalesBackgroundRef.current;
    if (!viewer || !viewer.world || viewer.world.getItemCount() === 0) return;

    const image = viewer.world.getItemAt(0);
    if (!image) return;

    const imageSize = image.getContentSize();
    const imageRect = image.getBounds();

    const topLeft = viewer.viewport.pixelFromPoint(
      imageRect.getTopLeft(),
      true
    );

    const bottomRight = viewer.viewport.pixelFromPoint(
      imageRect.getBottomRight(),
      true
    );

    const isOffset = tileSources[0].dzi_info.dzi_meta_data === 3;

    const imageWidthPx = bottomRight.x - topLeft.x;

    const viewerWidth = viewer.container.clientWidth;
    const visibleLeft = Math.max(topLeft.x, 0);
    const visibleRight = Math.min(bottomRight.x, viewerWidth);
    const visibleWidth = visibleRight - visibleLeft;

    const viewportBounds = viewer.viewport.getBounds();

    const imageTopLeft = viewer.viewport.viewportToImageCoordinates(
      viewportBounds.getTopLeft()
    );

    const imageBottomRight = viewer.viewport.viewportToImageCoordinates(
      viewportBounds.getBottomRight()
    );

    let accumulatedHeight = 0;

    for (
      let rulerIndex = 0;
      rulerIndex < tileSources[0].dzi_info.single_frame_info.length;
      rulerIndex++
    ) {

      const frameInfo =
        tileSources[0].dzi_info.single_frame_info[rulerIndex];

      const frameLength = isOffset
        ? tileSources[0].dzi_info.frame_lengths[0]
        : tileSources[0].dzi_info.frame_lengths[rulerIndex];

      const offset = isOffset
        ? tileSources[0].dzi_info.offset_values[rulerIndex]
        : 0;

      // -------- Conversion functions FOR THIS STREAM ONLY --------

      const pixelToUnits = (pixels) =>
        pixels * frameLength / frameInfo.frame_width;

      const unitToPixels = (units) =>
        units * frameInfo.frame_width / frameLength;

      // -----------------------------------------------------------

      const visibleStartUnits =
        PixelToUnits(imageTopLeft.x, frameLength, frameInfo.frame_height, offset);

      const visibleEndUnits =
        PixelToUnits(imageBottomRight.x, frameLength, frameInfo.frame_height, offset);

      const visibleRange =
        visibleEndUnits - visibleStartUnits;

      const targetTickCount = 10;
      const rawSpacing = visibleRange / targetTickCount;
      const spacing = niceNumber(rawSpacing);
      const subdivisionSpacing = spacing / 10;

      const firstSubdivision =
        Math.floor(visibleStartUnits / subdivisionSpacing) *
        subdivisionSpacing;

      const ruler = document.createElement("div");
      ruler.className = "x-ruler-row";

      const rulerViewportPoint =
        image.imageToViewportCoordinates(
          0,
          accumulatedHeight
        );

      const rulerScreenPoint =
        viewer.viewport.pixelFromPoint(
          rulerViewportPoint,
          true
        );

      ruler.style.position = "absolute";
      ruler.style.left = `${visibleLeft}px`;
      ruler.style.top = `${rulerScreenPoint.y}px`;
      ruler.style.width = `${visibleWidth}px`;
      ruler.style.pointerEvents = "none";
      ruler.style.display = "inline-block";
      ruler.style.width = "80px";

      const bgColor =
        scalesBg === 1
          ? "black"
          : scalesBg === 2
            ? "white"
            : "transparent";

      ruler.style.backgroundColor = bgColor;

      rulerContainer.appendChild(ruler);

      for (
        let value = firstSubdivision;
        value <= visibleEndUnits;
        value += subdivisionSpacing
      ) {
        const imageX =
          UnitToPixels(value, frameLength, frameInfo.frame_width, offset);

        const screenX =
          topLeft.x +
          (imageX / imageSize.x) * imageWidthPx;

        if (
          screenX < visibleLeft ||
          screenX > visibleRight
        ) {
          continue;
        }

        const subdivisionIndex =
          Math.round(value / subdivisionSpacing);

        const positionInMajor =
          subdivisionIndex % 10;

        let tickClass = "ruler-tick-minor-x";
        let showLabel = false;

        if (positionInMajor === 0) {
          tickClass = "ruler-tick-major-x";
          showLabel = true;
        }
        else if (positionInMajor === 5) {
          tickClass = "ruler-tick-medium-x";
        }
        const foregroundColor =
          scalesBg === 1 ? "white" : "black";

        const tick = document.createElement("div");
        tick.className = tickClass;
        tick.style.left = `${screenX - visibleLeft}px`;
        tick.style.backgroundColor = foregroundColor;
        ruler.appendChild(tick);

        if (showLabel) {
          const label = document.createElement("div");
          label.className = "ruler-label-x";
          label.style.left = `${screenX - visibleLeft}px`;
          label.textContent = value.toFixed(2);
          label.style.color = foregroundColor;
          ruler.appendChild(label);
        }
      }

      accumulatedHeight += frameInfo.frame_height;
    }
  };

  const updateVerticalScale = (viewer) => {
    const rulerContainer = document.getElementById("y-ruler");
    rulerContainer.innerHTML = "";

    if (!showScalesRef.current) return;
    if (scalesBackgroundRef.current === undefined || scalesBackgroundRef.current === null) return;
    const scalesBg = scalesBackgroundRef.current;
    if (!viewer || !viewer.world || viewer.world.getItemCount() === 0) return;

    const image = viewer.world.getItemAt(0);
    if (!image) return;

    const imageSize = image.getContentSize();
    const imageRect = image.getBounds();

    const topLeft = viewer.viewport.pixelFromPoint(
      imageRect.getTopLeft(),
      true
    );

    const bottomRight = viewer.viewport.pixelFromPoint(
      imageRect.getBottomRight(),
      true
    );

    const isOffset = tileSources[0].dzi_info.dzi_meta_data === 3;

    const imageHeightPx = bottomRight.y - topLeft.y;

    const viewerHeight = viewer.container.clientHeight;
    const visibleTop = Math.max(topLeft.y, 0);
    const visibleBottom = Math.min(bottomRight.y, viewerHeight);
    const visibleHeight = visibleBottom - visibleTop;

    const viewportBounds = viewer.viewport.getBounds();

    const imageTopLeft = viewer.viewport.viewportToImageCoordinates(
      viewportBounds.getTopLeft()
    );

    const imageBottomRight = viewer.viewport.viewportToImageCoordinates(
      viewportBounds.getBottomRight()
    );

    let accumulatedWidth = 0;

    for (
      let rulerIndex = 0;
      rulerIndex < tileSources[0].dzi_info.single_frame_info.length;
      rulerIndex++
    ) {

      const frameInfo =
        tileSources[0].dzi_info.single_frame_info[rulerIndex];

      const frameLength = isOffset
        ? tileSources[0].dzi_info.frame_lengths[0]
        : tileSources[0].dzi_info.frame_lengths[rulerIndex];

      const offset = isOffset
        ? tileSources[0].dzi_info.offset_values[rulerIndex]
        : 0;

      // -------- Conversion functions FOR THIS STREAM ONLY --------

      const pixelToUnits = (pixels) =>
        pixels * frameLength / frameInfo.frame_height - offset;

      const unitToPixels = (units) =>
        (units + offset) * frameInfo.frame_height / frameLength;

      // -----------------------------------------------------------

      const visibleStartUnits = PixelToUnits(
        imageSize.y - imageBottomRight.y, frameLength, frameInfo.frame_height, offset
      );

      const visibleEndUnits = PixelToUnits(
        imageSize.y - imageTopLeft.y, frameLength, frameInfo.frame_height, offset
      );

      const visibleRange = visibleEndUnits - visibleStartUnits;

      const targetTickCount = 10;
      const rawSpacing = visibleRange / targetTickCount;
      const spacing = niceNumber(rawSpacing);
      const subdivisionSpacing = spacing / 10;

      const firstSubdivision =
        Math.floor(visibleStartUnits / subdivisionSpacing) *
        subdivisionSpacing;

      const ruler = document.createElement("div");
      ruler.className = "y-ruler-column";

      const rulerViewportPoint = image.imageToViewportCoordinates(
        accumulatedWidth,
        0
      );

      const rulerScreenPoint = viewer.viewport.pixelFromPoint(
        rulerViewportPoint,
        true
      );

      ruler.style.position = "absolute";
      ruler.style.left = `${rulerScreenPoint.x}px`;
      ruler.style.top = `${visibleTop}px`;
      ruler.style.height = `${visibleHeight}px`;
      ruler.style.pointerEvents = "none";
      ruler.style.display = "inline-block";
      ruler.style.width = "80px";

      const bgColor =
        scalesBg === 1
          ? "black"
          : scalesBg === 2
            ? "white"
            : "transparent";

      ruler.style.backgroundColor = bgColor;
      rulerContainer.appendChild(ruler);

      for (
        let value = firstSubdivision;
        value <= visibleEndUnits;
        value += subdivisionSpacing
      ) {

        const imageY =
          imageSize.y - UnitToPixels(value, frameLength, frameInfo.frame_height, offset);

        const screenY =
          topLeft.y +
          (imageY / imageSize.y) * imageHeightPx;

        if (
          screenY < visibleTop ||
          screenY > visibleBottom
        ) {
          continue;
        }

        const subdivisionIndex =
          Math.round(value / subdivisionSpacing);

        const positionInMajor =
          subdivisionIndex % 10;

        let tickClass = "ruler-tick-minor";
        let showLabel = false;

        if (positionInMajor === 0) {
          tickClass = "ruler-tick-major";
          showLabel = true;
        }
        else if (positionInMajor === 5) {
          tickClass = "ruler-tick-medium";
        }
        const foregroundColor =
          scalesBg === 1 ? "white" : "black";

        const tick = document.createElement("div");
        tick.className = tickClass;
        tick.style.top = `${screenY - visibleTop}px`;
        tick.style.backgroundColor = foregroundColor;
        ruler.appendChild(tick);

        if (showLabel) {
          const label = document.createElement("div");
          label.className = "ruler-label";
          label.style.top = `${screenY - visibleTop}px`;
          label.textContent = value.toFixed(2);
          label.style.color = foregroundColor;
          ruler.appendChild(label);
        }
      }

      accumulatedWidth += frameInfo.frame_width;
    }
  };

  const toggleDrawingMode = () => {
    if (annotoriousInstance) {
      const newDrawingMode = !drawingMode;
      annotoriousInstance.setDrawingEnabled(newDrawingMode);
      setDrawingMode(newDrawingMode);
    }
  };

  const toggleScales = () => {
    const newShowScales = !showScales
    setShowScales(newShowScales);
  };

  const toggleScalesBg = () => {
    const newScalesBg = (scalesBackground + 1) % 3
    setScalesBackground(newScalesBg);
  };

  const positionFloatingDiv = (annotation, viewer) => {
    if (!annotation || !viewer) return;
    const bounds = annotation.target.selector.geometry.bounds; // Get the SVG selector (e.g., rect:x,y,width,height)

    if (bounds) {
      const { maxX, maxY } = bounds; // Get the bottom-right corner of the annotation

      // Convert annotation coordinates to viewer pixel coordinates
      const viewportPoint = viewer.viewport.imageToViewerElementCoordinates(
        new OpenSeadragon.Point(maxX, maxY)
      );

      setFloatingDivPosition({
        top: viewportPoint.y + 10, // Add padding below the annotation
        left: viewportPoint.x + 10, // Add padding to the right of the annotation
      });
    }
  };

  const downloadAnnotations = () => {
    if (annotoriousInstance) {
      const data = annotoriousInstance.getAnnotations();
      const jsonString = JSON.stringify(data, null, 2); // Pretty-print with 2 spaces

      // Create a Blob with the JSON data
      const blob = new Blob([jsonString], { type: 'application/json' });

      // Generate a URL for the Blob
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = "data.json";
      a.click();

      // Cleanup: revoke the URL to free memory
      URL.revokeObjectURL(url);
    }
  }

  const uploadJsonFile = (event) => {
    const file = event.target.files[0];
    if (file) {
      const reader = new FileReader();
      reader.onload = (e) => {
        try {
          const jsonData = JSON.parse(e.target.result); // Parse the JSON content
          if (annotoriousInstance) {
            setJsonData(jsonData);
            annotoriousInstance.setAnnotations(jsonData);
          }
        } catch (err) {
          alert('Invalid JSON file. Please upload a valid JSON file.');
        }
      };
      reader.readAsText(file);
    }
  };

  const closeFloatingDiv = () => {
    setFloatingDivPosition(null);

    // Deselect the current annotation
    if (annotoriousInstance) {
      annotoriousInstance.cancelSelected();
    }
  };

  const handleDeleteBody = (id) => {
    if (annotoriousInstance && annotoriousInstance.getSelected().length > 0) {
      const updatedBodies = buffAnnotation.bodies.filter((body) => body.id !== id);
      const updatedAnnotation = {
        ...buffAnnotation, // Copy the current annotation properties
        bodies: updatedBodies // Add the new body to the bodies array
      };
      annotoriousInstance.updateAnnotation(updatedAnnotation);
      setBuffAnnotation(JSON.parse(JSON.stringify(updatedAnnotation)))
    }
  }

  const handleDelete = () => {
    if (annotoriousInstance && annotoriousInstance.getSelected().length > 0) {
      annotoriousInstance.removeAnnotation(annotoriousInstance.getSelected()[0].id);
      setBuffAnnotation(null);
      closeFloatingDiv();
    }
  };

  const handleSave = (val, purpose) => {
    if (annotoriousInstance && annotoriousInstance.getSelected().length > 0) {
      if (val === "") {
        return
      }
      const newCommentBody = {
        id: `body-${Date.now()}`, // Generate a unique ID for the new body
        type: "TextualBody",
        annotation: annotoriousInstance.getSelected()[0].id, // Link this body to the current annotation
        purpose: purpose, // Purpose of the body
        value: val, // The comment text
        creator: annotoriousInstance.getSelected()[0].target.creator,
        created: new Date().toISOString() // Timestamp for the comment creation
      };

      // Add the new body to the current annotation's bodies
      const updatedAnnotation = {
        ...buffAnnotation, // Copy the current annotation properties
        bodies: [...buffAnnotation.bodies, newCommentBody] // Add the new body to the bodies array
      };

      // Update the annotation in the Annotorious instance
      annotoriousInstance.updateAnnotation(updatedAnnotation);
      setBuffAnnotation(JSON.parse(JSON.stringify(updatedAnnotation)))
      setComment("");
      setNewTag("");
    }
  };

  const handleZoomSliderChange = (event, newValue) => {
    if (viewerInstance !== null) {
      setZoomValue(newValue);
      viewerInstance.viewport.zoomTo(newValue);
    }
  };

  const handleXSliderChange = (event, newValue) => {
    if (viewerInstance !== null) {
      setXValue(newValue);
      const newImageX = UnitToPixelsOld(newValue);

      // Convert image (newX, yValue) to viewport coordinates
      const imagePoint = new OpenSeadragon.Point(newImageX, UnitToPixelsOld(yValue));
      const viewportPoint = viewerInstance.viewport.imageToViewportCoordinates(imagePoint);

      // Pan to that viewport coordinate
      viewerInstance.viewport.panTo(viewportPoint);
    }
  };

  const handleYSliderChange = (event, newValue) => {
    if (viewerInstance !== null) {
      setYValue(newValue);
      const newImageY = UnitToPixelsOld(newValue);

      const imageHeight = viewerInstance.world.getItemAt(0).getContentSize().y;
      const invertedY = imageHeight - newImageY; // ⬅️ Flip Y-axis

      const imagePoint = new OpenSeadragon.Point(UnitToPixelsOld(xValue), invertedY);
      const viewportPoint = viewerInstance.viewport.imageToViewportCoordinates(imagePoint);

      viewerInstance.viewport.panTo(viewportPoint);
    }
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", justifyContent: "center", alignItems: "center" }}>
      <Box sx={{
        display: "flex",
        flexDirection: "row",
        justifyContent: "center",
        alignItems: "center",
        width: "90%",
      }}>
        <Box sx={{
          display: "flex",
          flex: 1,
          flexDirection: "row",
          justifyContent: "flex-start",
          alignItems: "center",
        }}>
          <Button
            variant="contained"
            color="primary"
            onClick={() => {
              if (debugMode === false) {
                setScreenAddress(CAMPAIGN_ADDRESS);
              } else {
                setScreenAddress(HOME_ADDRESS);
                setDebugMode(false);
              }
            }}
            sx={{
              mt: 3,
              px: 4,
              backgroundColor: "#007bff"
            }}
          >
            Back
          </Button>
        </Box>
        <Box
          sx={{
            display: "flex",
            flex: 1,
            flexDirection: "row",
            justifyContent: "flex-start",
            alignItems: "center",
          }}
        >
          <Button
            variant="contained"
            color="primary"
            onClick={toggleScalesBg}
            sx={{
              mt: 3,
              px: 4,
              backgroundColor: "#007bff"
            }}
          >
            {scalesBackground === 0 ? "Set Dark Scale Bg" : scalesBackground === 1 ? "Set White Scale Bg" : "Remove Scale Bg"}
          </Button>
        </Box>
        <Box
          sx={{
            display: "flex",
            flex: 1,
            flexDirection: "row",
            justifyContent: "flex-start",
            alignItems: "center",
          }}
        >
          <Button
            variant="contained"
            color="primary"
            onClick={toggleScales}
            sx={{
              mt: 3,
              px: 4,
              backgroundColor: "#007bff"
            }}
          >
            {showScales ? "Hide Scales" : "Show Scales"}
          </Button>
        </Box>
        <Box sx={{
          display: "flex",
          flex: 1,
          flexDirection: "row",
          justifyContent: "flex-start",
          alignItems: "center",
        }}>
          <Button
            variant="contained"
            color="primary"
            onClick={toggleDrawingMode}
            sx={{
              mt: 3,
              px: 4,
              backgroundColor: "#007bff"
            }}
          >
            {drawingMode ? 'Disable Drawing Mode' : 'Enable Drawing Mode'}
          </Button>
        </Box>
        <Box sx={{
          display: "flex",
          flex: 1,
          flexDirection: "row",
          justifyContent: "flex-start",
          alignItems: "center",
        }}>
          <Button
            variant="contained"
            color="primary"
            onClick={downloadAnnotations}
            sx={{
              mt: 3,
              px: 4,
              backgroundColor: "#007bff"
            }}
          >
            Download Annotation
          </Button>
        </Box>
        <Box sx={{
          display: "flex",
          flex: 1,
          flexDirection: "row",
          justifyContent: "flex-start",
          alignItems: "center",
        }}>
          <Button
            component="label"
            variant="contained"
            color="primary"
            sx={{
              mt: 3,
              px: 4,
              backgroundColor: "#007bff"
            }}
            tabIndex={-1}
          >
            Upload Annotation
            <VisuallyHiddenInput
              type="file"
              onChange={(e) => uploadJsonFile(e)}
            />
          </Button>
        </Box>
      </Box>
      <div style={{
        display: "flex",
        flexDirection: "row",
        justifyContent: "space-between",
        alignItems: "center",
        width: "100%",
      }}>
        <Box sx={{ width: "30%", padding: 2 }}>
          <Typography gutterBottom>Zoom: {zoomValue}</Typography>
          <Slider
            value={zoomValue}
            min={minZoomValue}
            max={maxZoomValue}
            step={0.01}
            onChange={handleZoomSliderChange}
            aria-label="Zoom Slider"
          />
        </Box>
        <Box sx={{ width: "30%", padding: 2 }}>
          <Typography gutterBottom>X: {xValue}</Typography>
          <Slider
            value={xValue}
            min={minXValue}
            max={maxXValue}
            step={0.01}
            onChange={handleXSliderChange}
            aria-label="X Slider"
          />
        </Box>
        <Box sx={{ width: "30%", padding: 2 }}>
          <Typography gutterBottom>Y: {yValue}</Typography>
          <Slider
            value={yValue}
            min={minYValue}
            max={maxYValue}
            step={0.01}
            onChange={handleYSliderChange}
            aria-label="Y Slider"
          />
        </Box>
      </div>

      <div style={{ position: 'relative', width: '100%', height: '600px' }}>
        <div
          ref={viewerDivRef}
          id="openseadragon-viewer"
          style={{
            position: 'absolute',
            top: '1px', // offset by X ruler height
            left: '1px', // offset by Y ruler width
            right: 0,
            bottom: 0,
            backgroundColor: '#333',
          }}
        ></div>

        {/* Horizontal Ruler */}
        <div id="x-ruler"></div>
        {/* Vertical Ruler */}
        <div id="y-ruler"></div>
      </div>

      {/* Floating Div */}
      {floatingDivPosition && annotoriousInstance && annotoriousInstance.getSelected().length > 0 && annotoriousInstance.getSelected()[0] && (
        <Box
          sx={{
            position: "absolute",
            top: `${floatingDivPosition.top}px`,
            left: `${floatingDivPosition.left}px`,
            backgroundColor: "white",
            padding: 2,
            borderRadius: 1,
            zIndex: 1000,
            width: "auto",
            boxShadow: 3,
          }}
        >
          <IconButton
            size="small"
            onClick={closeFloatingDiv}
            sx={{ position: "absolute", top: 4, left: 4 }}
          >
            <CloseIcon fontSize="small" />
          </IconButton>
          <IconButton
            size="small"
            onClick={handleDelete}
            sx={{ position: "absolute", top: 4, right: 4 }}
          >
            <DeleteIcon fontSize="small" />
          </IconButton>
          {/* Row 1: Header with ID */}
          <Typography variant="body2" sx={{ mb: 1, mt: 4 }}>
            <strong>ID:</strong> {annotoriousInstance.getSelected()[0].id}
          </Typography>

          {/* Row 2: Comments */}
          {annotoriousInstance.getSelected()[0].bodies
            ?.filter((body) => body.purpose === ANNOTATION_TYPE_COMMENT)
            .map((body) => (
              <Box
                key={body.id}
                sx={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center",
                  mb: 1,
                  p: 1,
                  bgcolor: "#f9f9f9",
                  borderRadius: 1,
                }}
              >
                <Typography variant="body2">{body.value}</Typography>
                <IconButton
                  size="small"
                  color="error"
                  onClick={() => handleDeleteBody(body.id)}
                >
                  <DeleteIcon fontSize="small" />
                </IconButton>
              </Box>
            ))}

          {/* Row 3: New Comment Input */}
          <TextField
            fullWidth
            multiline
            rows={3}
            value={comment}
            onChange={(e) => setComment(e.target.value)}
            placeholder="Add a comment"
            variant="outlined"
            size="small"
            sx={{ mb: 2 }}
          />

          {/* Row 4: Action Buttons */}
          <Stack direction="row" spacing={1} justifyContent="flex-end" sx={{ mb: 2 }}>
            <Button
              size="medium"
              variant="contained"
              disabled={!(comment !== "")}
              onClick={() => handleSave(comment, ANNOTATION_TYPE_COMMENT)}
            >
              Add Comment
            </Button>
          </Stack>

          {/* Row 5: Tag Chips */}
          <Box sx={{ display: "flex", flexWrap: "wrap", gap: 1, mb: 2 }}>
            {buffAnnotation.bodies
              .filter((body) => body.purpose === ANNOTATION_TYPE_TAG)
              .map((tag) => (
                <Chip
                  key={tag.id}
                  label={tag.value}
                  onDelete={() => handleDeleteBody(tag.id)}
                  deleteIcon={<DeleteIcon color='white' />}
                  sx={{
                    bgcolor: (theme) => theme.palette.primary.main,
                    color: (theme) => theme.palette.primary.contrastText,
                  }}
                />
              ))}
          </Box>

          {/* Row 6: New Tag Input */}
          <Box sx={{ display: "flex", flexWrap: "wrap", gap: 1, mb: 2 }}>
            {CommonLabels.
              filter((labelName) => {
                const existingTagValues = buffAnnotation.bodies
                  .filter((body) => body.purpose === ANNOTATION_TYPE_TAG)
                  .map((tag) => tag.value);
                return !existingTagValues.includes(labelName);
              }).map((tag, index) => (
                <Chip
                  key={index}
                  label={tag}
                  onClick={() => handleSave(tag, ANNOTATION_TYPE_TAG)}
                  sx={{ bgcolor: "#e0e0e0" }}
                />
              ))}
          </Box>
        </Box>
      )}

      {/* Floating Tooltip */}
      <Box
        id="coord-tooltip"
        sx={{
          position: 'absolute',
          pointerEvents: 'none',
          backgroundColor: 'rgba(255,255,255,0.9)',
          border: '1px solid #999',
          px: 1,
          py: 0.5,
          fontSize: '10px',
          color: 'black',
          borderRadius: 1,
          display: 'none',
          zIndex: 100,
        }}
      >
        X: 0, Y: 0
      </Box>
    </div>
  );
};

export default Annotation;
