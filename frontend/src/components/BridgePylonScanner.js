import React, { useEffect, useState } from "react";
import {
  Power,
  Settings,
  Sun,
  RotateCcw,
  Square,
  Grid3X3,
  ChevronDown,
  Building2,
  Navigation,
} from "lucide-react";
import "./StylesBridge.css";
import Annotation from "./Annotation.js";
import {
  API_ADDRESS,
  ColNumberToString,
  ColStringToNumber,
} from "../common";
import Hls from "hls.js";
function StatusLed({ label, on = true }) {
  return (
    <div className="status-led">
      <span className={on ? "led on" : "led"} />
      <span>{label}</span>
    </div>
  );
}

function PhysicalButton({ type = "dark", icon, label, sublabel, onClick }) {
  return (
    <button className={`physical-button ${type}`} onClick={onClick}>
      <div className="button-lamp" />
      <div className="button-icon">{icon}</div>
      <div className="button-label">{label}</div>
      {sublabel && <div className="button-sublabel">{sublabel}</div>}
    </button>
  );
}

function RotarySelector({
  title,
  value,
  values = [],
  onChange,
  actionLabel,
}) {
  return (
    <section className="selector-card">
      <div className="selector-title">{title}</div>

      <div className="selector-body">
        <div className="knob-block">
          <div className="knob">
            <div className="knob-pointer" />
          </div>

          <div className="knob-scale">
            <span>−</span>
            <span>+</span>
          </div>
        </div>

        <div className="select-stack">

          <select
            className="display-select"
            value={value}
            onChange={(e) => onChange?.(e.target.value)}
          >
            {values.map((item) => (
              <option key={item.value} value={item.value}>
                {item.label}
              </option>
            ))}
          </select>

          <button
            className="small-action"
            type="button"
          >
            {actionLabel}
          </button>

        </div>
      </div>
    </section>
  );
}

function DepthGauge() {
  const ticks = ["0m", "-5m", "-10m", "-15m", "-20m", "-25m", "-30m", "-35m", "-40m"];
  return (
    <div className="depth-panel">
      <div className="water-label">WATER SURFACE</div>
      <div className="water-line" />
      <div className="depth-gauge">
        <div className="tick-labels">
          {ticks.map((t) => <span key={t}>{t}</span>)}
        </div>
        <div className="gauge-track">
          <div className="gauge-fill" />
          <div className="depth-marker">◄ -18.4m</div>
        </div>
      </div>
      <div className="sea-bed">SEA BED</div>

      <div className="progress-card">
        <div>SCAN PROGRESS</div>
        <strong>63%</strong>
        <span>DEPTH: <b>18.4 m</b></span>
      </div>
    </div>
  );
}
function MosaicView({
    mode,
    viewerMode,
    annotationData,
    debugMode,
    videoRef,
    videoRefs,
    streamConfigs,
    streamsPerRow,
    streamSource,
    showLiveStream,
    isFullscreen,
    setIsFullscreen,
    fullscreenIndex,
    setFullscreenIndex,
})  {
//   const isMultiStream = streamSource === "multi";
  const isMultiStream =
  // here add a condition to check the numberOf Stream !=1 when
   (streamSource === "multi" )||
        streamSource === "test_rta";
        const isSingleStreamMultiStream  = streamConfigs.length === 1 && isMultiStream;




  return (
    <section className="viewer">
      <div className="viewer-title">
        {viewerMode === "dzi"
          ? "STITCHED MOSAIC VIEW"
          : "LIVE SCAN VIEW"}
      </div>

      <div className="viewer-content">
        <DepthGauge />

        <div
          className={`image-pane ${
            isFullscreen ? "fullscreen-pane" : ""
          }`}
        >

          {/* DZI Fullscreen */}
          {viewerMode === "dzi" && (
            <button
              className="fullscreen-toggle"
              onClick={() =>
                setIsFullscreen(!isFullscreen)
              }
            >
              {isFullscreen
                ? "Normal Screen"
                : "Fullscreen"}
            </button>
          )}

        
         {/* LIVE VIDEO */}
{/* LIVE VIDEO */}
{viewerMode === "video" && (

    isMultiStream && !isSingleStreamMultiStream ? (

 <div

    className="multi-grid"

    style={{

        gridTemplateColumns:
            `repeat(${streamsPerRow}, 1fr)`,

        gridTemplateRows:
            `repeat(${Math.ceil(
                streamConfigs.length /
                streamsPerRow
            )}, 1fr)`,

    }}

>
          {streamConfigs.map((stream, index) => (

<div
    key={stream.id}
    className={`multi-stream-pane ${
        fullscreenIndex === index
            ? "multi-stream-fullscreen"
            : ""
    }`}
    style={{
        ...(fullscreenIndex !== null &&
        fullscreenIndex !== index
            ? { display: "none" }
            : {}),
        ...(streamSource === "test_rta" &&
        index === 0 &&
        !showLiveStream
            ? { display: "none" }
            : {}),
    }}
>

                   <button
    className="fullscreen-toggle"
    onClick={async (e) => {

        if (fullscreenIndex === index) {

            if (document.fullscreenElement) {
                await document.exitFullscreen();
            }

            setFullscreenIndex(null);

        } else {

            setFullscreenIndex(index);

            const pane = e.currentTarget.closest(".multi-stream-pane");

if (pane?.requestFullscreen) {
    await pane.requestFullscreen();
}

setFullscreenIndex(index);

        }

    }}
>
                        {fullscreenIndex === index
                            ? "Normal Screen"
                            : "Fullscreen"}
                    </button>

                    <video
                        ref={videoRefs.current[index]}
                        autoPlay
                        muted
                        playsInline
                        className="multi-stream-video"
                    />

                </div>

            ))}

        </div>

    ) : (

        <>
            <video
                ref={isSingleStreamMultiStream ?  videoRefs.current[0]:videoRef}
                autoPlay
                muted
                playsInline
                className="single-stream-video"
            />

            <div className="viewer-footer">

                <span className="recording">
                    RECORDING ●
                </span>

                <span>
                    FRAMES: 2842
                </span>

                <span className="quality">
                    QUALITY: 98%
                </span>

                <span>
                    ELAPSED: 00:23:47
                </span>

            </div>

        </>

    )

)}
          {/* STITCHING */}
          {viewerMode === "stitching" && (
            <div className="stitch-overlay">
              <div className="stitch-box">
                <h3>STITCHING MOSAIC</h3>

                <div className="progress-bar">
                  <span />
                </div>

                <p>
                  Aligning frames · Generating DZI
                  pyramid
                </p>
              </div>
            </div>
          )}

          {/* DZI */}
          {viewerMode === "dzi" &&
            annotationData && (
              <div
                style={{
                  width: "100%",
                  height: "100%",
                  overflow: "hidden",
                  background: "#111",
                }}
              >
                <Annotation
                  selectedCampaignName={
                    annotationData.selectedCampaignName
                  }
                  tileSources={
                    annotationData.tileSources
                  }
                  debugMode={debugMode}
                  setDebugMode={() => {}}
                  singleDziMode={
                    annotationData.singleDziMode
                  }
                  setScreenAddress={() => {}}
                />
              </div>
            )}
        </div>
      </div>
    </section>
  );
}

function BridgePylonRecorder({
  recordFolder,
  frameSkip,
  recordedVideos,
  setRecordedVideos,
  handleRecordStitch,
  debugMode,
  selectedCampaign,
  scannerMode = "add",


onRecordingFinished,

onClose,
}) {
const [mode, setMode] = useState("stopped");

const [annotationData, setAnnotationData] =
  useState(null);

const [viewerMode, setViewerMode] =
  useState("video");
const [mediaRecorder, setMediaRecorder] =
  useState(null);
const [mediaRecorders, setMediaRecorders] = useState([]);
const [recordedChunks, setRecordedChunks] =
  useState([]);

const [activeStream, setActiveStream] = useState(null);

const [isFullscreen, setIsFullscreen] =
  useState(false);
  const [fullscreenIndex, setFullscreenIndex] =
    useState(null);
  const [rowVal, setRowVal] = useState(0);
const [colVal, setColVal] = useState("A");
const [dziName, setDziName] = useState("0_A");
const [useCustomPosition, setUseCustomPosition] = useState(false);
const [customPosition, setCustomPosition] = useState("");
const [campaignFrameSkip, setCampaignFrameSkip] = useState(10);
const videoRef = React.useRef(null);
const [campaignRecordedVideos, setCampaignRecordedVideos] = useState([]);
const [videoDirection] = useState(0);
const [videoReverseFlags, setVideoReverseFlags] = useState([]);
const [singleVideoDzi, setSingleVideoDzi] = useState(false);
const [reverseSingleVideo, setReverseSingleVideo] = useState(false);
const [streamSource, setStreamSource] = useState("multi");

const STREAM_SOURCES = {
    CAMERA: "camera",
    TEST: "test",
    NETWORK: "network",
    DERIVED: "derived",
    MULTI: "multi",
    TEST_RTA: "test_rta",
};
const [isStreaming, setIsStreaming] = useState(false);
const [isRecording, setIsRecording] = useState(false);
const peerConnectionRef = React.useRef(null);
const activeStreamRef = React.useRef(null);
const STREAM_TYPES = {
    S3: "s3",
    HLS: "hls",
    DTG3: "dtg3",
    TEST_STREAM1: "test_stream1",
    TEST_STREAM2: "test_stream2",
    TEST_STREAM3: "test_stream3",
    TEST_STREAM4: "test_stream4",
};
const RTA_STREAM_OPTIONS = {
    TEST_RTA_STREAM1: "test_rta_stream1",
    TEST_RTA_STREAM2: "test_rta_stream2",
    TEST_RTA_STREAM3: "test_rta_stream3",
    TEST_RTA_STREAM4: "test_rta_stream4",
};

const [rtaStreamType, setRtaStreamType] = useState(
    RTA_STREAM_OPTIONS.TEST_RTA_STREAM1
);
const [streamType, setStreamType] = useState(STREAM_TYPES.S3);
const hlsRef = React.useRef(null);
const hlsRefs = React.useRef([]);

const [streamsPerRow, setStreamsPerRow] = useState(2);
const [numberOfStreams, setNumberOfStreams] = useState(1);
const [numberOfStreamsOptions, setNumberOfStreamsOptions] = useState(
    [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
);
useEffect(() => {
    if (streamSource === STREAM_SOURCES.TEST_RTA) {
        setNumberOfStreams(2);
        setStreamsPerRow(2);
        setStreamType(STREAM_TYPES.HLS);
    }
}, [streamSource]);
const [showLiveStream, setShowLiveStream] = useState(true);
const STREAM_CONFIGS = React.useMemo(() => {

    return Array.from(
        { length: numberOfStreams },
        (_, index) => ({

            id: index + 1,

            name: `Stream ${index + 1}`,

            s3Url:
                API_ADDRESS +
                "/dzis/testStream?type=s3",

            hlsUrl:
                API_ADDRESS +
                "/dzis/testStream/hls/?type=hls",

        })
    );

}, [numberOfStreams]);
const videoRefs = React.useRef(
    STREAM_CONFIGS.map(() => React.createRef())
);
const [shouldStartStream, setShouldStartStream] = useState(false);
useEffect(() => {

    videoRefs.current = Array.from(
        { length: numberOfStreams },
        (_, index) =>
            videoRefs.current[index] ??
            React.createRef()
    );

}, [numberOfStreams]);
const [activeStreams, setActiveStreams] = useState([]);

const config = {
  iceServers: [
    {
      urls: ["stun:stun.l.google.com:19302"],
    },
  ],
};
const TEST_VIDEO =
    API_ADDRESS + "/dzis/testStream?type=s3";

const HLS_VIDEO =
    API_ADDRESS + "/dzis/testStream/hls/?type=hls";
const HLS_VIDEO_RTA =
    API_ADDRESS + "/dzis/testStream/hls/?type=hls&derived=true";
// const TEST_VIDEO =
//     "https://01traindata.s3.us-east-2.amazonaws.com/2022_09_26_BallastTank_Insp_Competition/Cell+5+-+Photogrammetry/ballast1.mp4";
const getRemoteSdp = async (pc) => {
  try {
    const posturl = "/api/webrtc/stream/receiver/H264_AAC";

    const contents = btoa(pc.localDescription.sdp);

    const blob = new Blob([contents], {
      type: "application/octet-stream",
    });

    const formdata = new FormData();

    formdata.append("file", blob, "offer");

    const response = await fetch(
      API_ADDRESS + posturl,
      {
        method: "POST",
        body: formdata,
      }
    );

    if (!response.ok) {
      throw new Error("Failed to fetch remote SDP");
    }

    const answer = await response.text();

    await pc.setRemoteDescription(
      new RTCSessionDescription({
        type: "answer",
        sdp: atob(answer),
      })
    );

  } catch (err) {
    console.error(err);
  }
};
const handleNegotiationNeededEvent = async (pc) => {
  try {

    const offer = await pc.createOffer();

    await pc.setLocalDescription(offer);

    await getRemoteSdp(pc);

  } catch (err) {
    console.error(err);
  }
};
const startDTG3Stream = async () => {
    const response = await fetch(
        API_ADDRESS + "/dzis/testStream?type=dtg3"
    );

    if (!response.ok) {
        throw new Error(
            `Failed to start DTG3 stream: ${response.status}`
        );
    }

    const data = await response.json();

    if (!data.hlsUrl) {
        throw new Error(
            "DTG3 backend did not return hlsUrl"
        );
    }

    console.log("DTG3 HLS URL:", data.hlsUrl);

    return data.hlsUrl;
};
const startStreaming = async () => {
    try {

        if (isStreaming) return;

        let stream = null;


        //
        // ============================================================
        // CAMERA
        // ============================================================
        //
        if (streamSource === STREAM_SOURCES.CAMERA) {

            stream =
                await navigator.mediaDevices.getUserMedia({
                    video: true,
                    audio: false,
                });

            videoRef.current.srcObject = stream;

            await videoRef.current.play();

            setActiveStream(stream);

            activeStreamRef.current = stream;

            setIsStreaming(true);

            return;
        }


        //
        // ============================================================
        // TEST STREAM
        // ============================================================
        //
        if (streamSource === STREAM_SOURCES.TEST) {

            const video = videoRef.current;

            video.pause();
            video.srcObject = null;
            video.removeAttribute("src");

            video.crossOrigin = "anonymous";
            video.loop = true;
            video.muted = true;
            video.playsInline = true;


            //
            // --------------------------------------------------------
            // S3
            // --------------------------------------------------------
            //
            if (streamType === STREAM_TYPES.S3) {

                video.src = TEST_VIDEO;

                video.load();

                await new Promise(
                    (resolve, reject) => {

                        video.onplaying = resolve;

                        video.onerror = () => {
                            reject(
                                new Error(
                                    "Failed to play S3 stream"
                                )
                            );
                        };

                        video.play().catch(reject);
                    }
                );
            }


            //
            // --------------------------------------------------------
            // NORMAL HLS
            // --------------------------------------------------------
            //
            else if (
                streamType === STREAM_TYPES.HLS
            ) {

                if (Hls.isSupported()) {

                    if (hlsRef.current) {

                        hlsRef.current.destroy();
                        hlsRef.current = null;
                    }

                    const hls = new Hls();

                    hlsRef.current = hls;

                    hls.loadSource(HLS_VIDEO);

                    hls.attachMedia(video);

                    hls.on(
                        Hls.Events.ERROR,
                        (event, data) => {

                            console.error(
                                "HLS ERROR",
                                event,
                                data
                            );
                        }
                    );

                    await new Promise(
                        (resolve, reject) => {

                            const handleManifest =
                                () => {

                                    cleanup();
                                    resolve();
                                };

                            const handleError =
                                (_, data) => {

                                    if (data.fatal) {

                                        cleanup();
                                        reject(data);
                                    }
                                };

                            const cleanup = () => {

                                hls.off(
                                    Hls.Events.MANIFEST_PARSED,
                                    handleManifest
                                );

                                hls.off(
                                    Hls.Events.ERROR,
                                    handleError
                                );
                            };

                            hls.on(
                                Hls.Events.MANIFEST_PARSED,
                                handleManifest
                            );

                            hls.on(
                                Hls.Events.ERROR,
                                handleError
                            );
                        }
                    );

                    await video.play();
                }

                else if (
                    video.canPlayType(
                        "application/vnd.apple.mpegurl"
                    )
                ) {

                    video.src = HLS_VIDEO;

                    await video.play();
                }

                else {

                    throw new Error(
                        "HLS not supported."
                    );
                }
            }


            //
            // --------------------------------------------------------
            // DTG3
            // --------------------------------------------------------
            //
            else if (
                streamType === STREAM_TYPES.DTG3
            ) {

                //
                // Ask Go backend to start FFmpeg.
                //
                const dtg3HlsUrl =
                    await startDTG3Stream();

                console.log(
                    "Starting DTG3 HLS:",
                    dtg3HlsUrl
                );


                //
                // Load the ACTUAL HLS URL directly.
                //
                if (Hls.isSupported()) {

                    if (hlsRef.current) {

                        hlsRef.current.destroy();
                        hlsRef.current = null;
                    }

                    const hls = new Hls();

                    hlsRef.current = hls;

                    hls.loadSource(
                        dtg3HlsUrl
                    );

                    hls.attachMedia(video);

                    hls.on(
                        Hls.Events.ERROR,
                        (event, data) => {

                            console.error(
                                "DTG3 HLS ERROR",
                                event,
                                data
                            );
                        }
                    );

                    await new Promise(
                        (resolve, reject) => {

                            const handleManifest =
                                () => {

                                    cleanup();
                                    resolve();
                                };

                            const handleError =
                                (_, data) => {

                                    if (data.fatal) {

                                        cleanup();
                                        reject(data);
                                    }
                                };

                            const cleanup = () => {

                                hls.off(
                                    Hls.Events.MANIFEST_PARSED,
                                    handleManifest
                                );

                                hls.off(
                                    Hls.Events.ERROR,
                                    handleError
                                );
                            };

                            hls.on(
                                Hls.Events.MANIFEST_PARSED,
                                handleManifest
                            );

                            hls.on(
                                Hls.Events.ERROR,
                                handleError
                            );
                        }
                    );

                    await video.play();
                }

                else if (
                    video.canPlayType(
                        "application/vnd.apple.mpegurl"
                    )
                ) {

                    video.src = dtg3HlsUrl;

                    await video.play();
                }

                else {

                    throw new Error(
                        "HLS not supported."
                    );
                }
            }


            //
            // --------------------------------------------------------
            // Capture stream
            // --------------------------------------------------------
            //
            if (video.captureStream) {

                stream =
                    video.captureStream();

            }
            else if (video.mozCaptureStream) {

                stream =
                    video.mozCaptureStream();

            }
            else {

                throw new Error(
                    "captureStream() not supported."
                );
            }


            setActiveStream(stream);

            activeStreamRef.current = stream;

            setIsStreaming(true);

            return;
        }


        //
        // ============================================================
        // NETWORK STREAM
        // ============================================================
        //
        if (
            streamSource === STREAM_SOURCES.NETWORK
        ) {

            stream = new MediaStream();

            const pc =
                new RTCPeerConnection(config);

            peerConnectionRef.current = pc;

            pc.ontrack = (event) => {

                stream.addTrack(
                    event.track
                );
            };

            pc.oniceconnectionstatechange = () => {

                console.log(
                    "ICE:",
                    pc.iceConnectionState
                );
            };

            pc.onnegotiationneeded =
                async () => {

                    await handleNegotiationNeededEvent(
                        pc
                    );
                };

            const response =
                await fetch(
                    API_ADDRESS +
                    "/api/webrtc/stream/codec/H264_AAC"
                );

            const codecs =
                await response.json();

            codecs.forEach((codec) => {

                pc.addTransceiver(
                    codec.Type,
                    {
                        direction: "sendrecv",
                    }
                );
            });

            videoRef.current.srcObject =
                stream;

            await videoRef.current.play();

            setActiveStream(stream);

            activeStreamRef.current =
                stream;

            setIsStreaming(true);

            return;
        }


        //
        // ============================================================
        // MULTI STREAM
        // ============================================================
        //
        if (
            streamSource === STREAM_SOURCES.MULTI
        ) {
            console.log("streamSource for multi stream", streamSource);
            const streams = [];


            //
            // Destroy existing HLS instances
            //
            hlsRefs.current.forEach(
                (hls) => hls?.destroy()
            );

            hlsRefs.current = [];


            //
            // Process every video
            //
            for (
                let i = 0;
                i < STREAM_CONFIGS.length;
                i++
            ) {

                const config =
                    STREAM_CONFIGS[i];

                const video =
                    videoRefs.current[i]?.current;

                if (!video) continue;


                //
                // Reset video
                //
                video.pause();

                video.srcObject = null;

                video.removeAttribute("src");

                video.crossOrigin =
                    "anonymous";

                video.loop = true;

                video.muted = true;

                video.playsInline = true;


                //
                // ====================================================
                // S3
                // ====================================================
                //
                // here add another condition for test_stream1, test_stream2, test_stream3, test_stream4 that if the streamType is either one of them. we need to use the s3 URL directly
                
                   if (
                    streamType === STREAM_TYPES.TEST_STREAM1 || streamType === STREAM_TYPES.TEST_STREAM2 || streamType === STREAM_TYPES.TEST_STREAM3 || streamType === STREAM_TYPES.TEST_STREAM4
                ) 
                {
                    const keyParams={
                        "test_stream1":"ballast",
                        "test_stream2":"outland",
                        "test_stream3":"cal1",
                        "test_stream4":"cal2"
                                        }
                    const keyParam = keyParams[streamType];
                    const url =
                        config.s3Url + `&key=${keyParam}`;

                    console.log(
                        `Starting S3 Stream ${
                            i + 1
                        }:`, 
                        url
                    );

                    video.src = url;

                    video.load();

                    await new Promise(
                        (resolve, reject) => {

                            video.onplaying =
                                resolve;

                            video.onerror = () => {

                                reject(
                                    new Error(
                                        `Failed to play S3 Stream ${
                                            i + 1
                                        }`
                                    )
                                );
                            };

                            video.play()
                                .catch(reject);
                        }
                    );
                    
                }
                 else if (
                    streamType === STREAM_TYPES.S3
                ) {

                    const url =
                        config.s3Url;

                    console.log(
                        `Starting S3 Stream ${
                            i + 1
                        }:`,
                        url
                    );

                    video.src = url;

                    video.load();

                    await new Promise(
                        (resolve, reject) => {

                            video.onplaying =
                                resolve;

                            video.onerror = () => {

                                reject(
                                    new Error(
                                        `Failed to play S3 Stream ${
                                            i + 1
                                        }`
                                    )
                                );
                            };

                            video.play()
                                .catch(reject);
                        }
                    );
                }


                //
                // ====================================================
                // NORMAL HLS
                // ====================================================
                //
                else if (
                    streamType === STREAM_TYPES.HLS
                ) {

                    const url =
                        config.hlsUrl;

                    console.log(
                        `Starting HLS Stream ${
                            i + 1
                        }:`,
                        url
                    );

                    const hls =
                        new Hls();

                    hlsRefs.current[i] =
                        hls;

                    hls.loadSource(url);

                    hls.attachMedia(video);

                    hls.on(
                        Hls.Events.ERROR,
                        (event, data) => {

                            console.error(
                                `HLS ERROR Stream ${
                                    i + 1
                                }`,
                                event,
                                data
                            );
                        }
                    );

                    await new Promise(
                        (resolve, reject) => {

                            const handleManifest =
                                () => {

                                    cleanup();
                                    resolve();
                                };

                            const handleError =
                                (_, data) => {

                                    if (data.fatal) {

                                        cleanup();
                                        reject(data);
                                    }
                                };

                            const cleanup = () => {

                                hls.off(
                                    Hls.Events.MANIFEST_PARSED,
                                    handleManifest
                                );

                                hls.off(
                                    Hls.Events.ERROR,
                                    handleError
                                );
                            };

                            hls.on(
                                Hls.Events.MANIFEST_PARSED,
                                handleManifest
                            );

                            hls.on(
                                Hls.Events.ERROR,
                                handleError
                            );
                        }
                    );

                    await video.play();
                }


                //
                // ====================================================
                // DTG3
                // ====================================================
                //
                else if (
                    streamType === STREAM_TYPES.DTG3
                ) {

                    //
                    // Start a DTG3 FFmpeg process
                    // and get its actual HLS URL.
                    //
                    const dtg3HlsUrl =
                        await startDTG3Stream();

                    console.log(
                        `Starting DTG3 Stream ${
                            i + 1
                        }:`,
                        dtg3HlsUrl
                    );


                    //
                    // Direct HLS playback
                    //
                    if (Hls.isSupported()) {

                        const hls =
                            new Hls();

                        hlsRefs.current[i] =
                            hls;

                        hls.loadSource(
                            dtg3HlsUrl
                        );

                        hls.attachMedia(
                            video
                        );

                        hls.on(
                            Hls.Events.ERROR,
                            (event, data) => {

                                console.error(
                                    `DTG3 HLS ERROR Stream ${
                                        i + 1
                                    }`,
                                    event,
                                    data
                                );
                            }
                        );

                        await new Promise(
                            (resolve, reject) => {

                                const handleManifest =
                                    () => {

                                        cleanup();
                                        resolve();
                                    };

                                const handleError =
                                    (_, data) => {

                                        if (
                                            data.fatal
                                        ) {

                                            cleanup();
                                            reject(
                                                data
                                            );
                                        }
                                    };

                                const cleanup =
                                    () => {

                                        hls.off(
                                            Hls.Events.MANIFEST_PARSED,
                                            handleManifest
                                        );

                                        hls.off(
                                            Hls.Events.ERROR,
                                            handleError
                                        );
                                    };

                                hls.on(
                                    Hls.Events.MANIFEST_PARSED,
                                    handleManifest
                                );

                                hls.on(
                                    Hls.Events.ERROR,
                                    handleError
                                );
                            }
                        );

                        await video.play();
                    }

                    else if (
                        video.canPlayType(
                            "application/vnd.apple.mpegurl"
                        )
                    ) {

                        video.src =
                            dtg3HlsUrl;

                        await video.play();
                    }

                    else {

                        throw new Error(
                            "HLS not supported."
                        );
                    }
                }


                //
                // ====================================================
                // Capture this video's stream
                // ====================================================
                //
                let capturedStream = null;

                if (video.captureStream) {

                    capturedStream =
                        video.captureStream();

                }
                else if (
                    video.mozCaptureStream
                ) {

                    capturedStream =
                        video.mozCaptureStream();

                }
                else {

                    throw new Error(
                        `captureStream() not supported for Stream ${
                            i + 1
                        }`
                    );
                }

                streams.push(
                    capturedStream
                );
            }


            //
            // Save all active streams
            //
            setActiveStreams(
                streams
            );

            setActiveStream(
                streams[0]
            );

            activeStreamRef.current =
                streams[0];

            setIsStreaming(true);

            return;
        }
        // ============================================================
// TEST RTA - FIXED 2 STREAMS
// ============================================================
if (streamSource === STREAM_SOURCES.TEST_RTA) {
    const streams = [];

    hlsRefs.current.forEach((hls) => hls?.destroy());
    hlsRefs.current = [];

    // Temporary flag to configure RTA source type
    // "s3"  -> use S3 source
    // "hls" -> use derived RTA HLS source
    const flagRtaStreamType = "s3";

    const RTA_S3_FIRST_STREAM =
    API_ADDRESS +
    "/dzis/testStream?type=s3";
    const rtaStreamUrls = {
        s3: {
            test_rta_stream1: [
                RTA_S3_FIRST_STREAM,
                API_ADDRESS +
                    "/dzis/testStream?derived=true&type=s3&key=1",
            ],

            test_rta_stream2: [
                RTA_S3_FIRST_STREAM,
                API_ADDRESS +
                    "/dzis/testStream?derived=true&type=s3&key=2",
            ],

            test_rta_stream3: [
                RTA_S3_FIRST_STREAM,
                API_ADDRESS +
                    "/dzis/testStream?derived=true&type=s3&key=3",
            ],

            test_rta_stream4: [
                RTA_S3_FIRST_STREAM,
                API_ADDRESS +
                    "/dzis/testStream?derived=true&type=s3&key=4",
            ],
        },

        hls: {
            test_rta_stream1: [
                HLS_VIDEO,
                API_ADDRESS +
                    "/dzis/testStream/hls/?type=hls&derived=true&rtaStreamKey=1",
            ],

            test_rta_stream2: [
                HLS_VIDEO,
                API_ADDRESS +
                    "/dzis/testStream/hls/?type=hls&derived=true&rtaStreamKey=2",
            ],

            test_rta_stream3: [
                HLS_VIDEO,
                API_ADDRESS +
                    "/dzis/testStream/hls/?type=hls&derived=true&rtaStreamKey=3",
            ],

            test_rta_stream4: [
                HLS_VIDEO,
                API_ADDRESS +
                    "/dzis/testStream/hls/?type=hls&derived=true&rtaStreamKey=4",
            ],
        },
    };

    const urls =
        rtaStreamUrls[flagRtaStreamType][rtaStreamType];
    console.log(urls)
    for (let i = 0; i < 2; i++) {
        const video = videoRefs.current[i]?.current;

        if (!video) continue;

        // Reset video
        video.pause();
        video.removeAttribute("src");
        video.crossOrigin = "anonymous";
        video.load();

        const url = urls[i];

        // =====================================================
        // RTA S3
        // =====================================================
        if (flagRtaStreamType === "s3") {
            video.src = url;
            video.load();

            await new Promise((resolve, reject) => {
                video.onplaying = resolve;

                video.onerror = () =>
                    reject(
                        new Error(
                            `Failed to play RTA S3 stream ${i + 1}`
                        )
                    );

                video.play().catch(reject);
            });
        }

        // =====================================================
        // RTA HLS
        // =====================================================
        else if (flagRtaStreamType === "hls") {
            if (Hls.isSupported()) {
                const hls = new Hls();

                hlsRefs.current[i] = hls;

                hls.loadSource(url);
                hls.attachMedia(video);

                await new Promise((resolve, reject) => {
                    hls.on(
                        Hls.Events.MANIFEST_PARSED,
                        resolve
                    );

                    hls.on(
                        Hls.Events.ERROR,
                        (_, data) => {
                            if (data.fatal) {
                                reject(
                                    new Error(
                                        `HLS playback failed for RTA stream ${
                                            i + 1
                                        }`
                                    )
                                );
                            }
                        }
                    );
                });

                await video.play();
            } else if (
                video.canPlayType(
                    "application/vnd.apple.mpegurl"
                )
            ) {
                video.src = url;
                await video.play();
            } else {
                throw new Error("HLS not supported.");
            }
        }

        // =====================================================
        // Capture stream - same as MULTI
        // =====================================================
        const capturedStream =
            video.captureStream();

        streams.push(capturedStream);
    }

    setActiveStreams(streams);
    setActiveStream(streams[0]);
    activeStreamRef.current = streams[0];
    setIsStreaming(true);

    return;
}

    }
    catch (err) {

        console.error(
            "Failed to start streaming:",
            err
        );

        //
        // Make sure partially-created
        // HLS instances don't remain alive.
        //
        hlsRefs.current.forEach(
            (hls) => hls?.destroy()
        );

        hlsRefs.current = [];

        if (hlsRef.current) {

            hlsRef.current.destroy();
            hlsRef.current = null;
        }

        setIsStreaming(false);
    }
};
useEffect(() => {
    if (!shouldStartStream || viewerMode !== "video") {
        return;
    }
    console.log("streamSource", streamSource);
    const isMulti = streamSource === STREAM_SOURCES.MULTI;
    if (!videoRef.current && streamSource !== STREAM_SOURCES.MULTI && streamSource !== STREAM_SOURCES.TEST_RTA && !isMulti) {
        return;
    }

    setShouldStartStream(false);
    startStreaming();
}, [shouldStartStream, viewerMode]);
const startRecording = () => {

    if (isRecording) return;

    //
    // ---------------- MULTI STREAM ----------------
    //
    if (
    streamSource === STREAM_SOURCES.MULTI ||
    streamSource === STREAM_SOURCES.TEST_RTA
) {

        if (!activeStreams.length) {

            alert("Please start the stream first.");

            return;
        }

        const recorders = [];

        activeStreams.forEach((stream, index) => {

            const recorder = new MediaRecorder(stream, {
                mimeType: "video/mp4",
            });

            const chunks = [];

            recorder.ondataavailable = (event) => {

                if (event.data.size > 0) {
                    chunks.push(event.data);
                }

            };

            recorder.onstop = () => {

                const blob = new Blob(chunks, {
                    type: recorder.mimeType,
                });

                const file = new File(
                    [blob],
                    `recording_stream_${index + 1}_${Date.now()}.mp4`,
                    {
                        type: blob.type,
                    }
                );

                //
                // Download
                //
                const url = URL.createObjectURL(blob);

                const a = document.createElement("a");

                a.href = url;

                a.download = file.name;

                document.body.appendChild(a);

                a.click();

                document.body.removeChild(a);

                URL.revokeObjectURL(url);

              if (scannerMode === "campaign") {

                setCampaignRecordedVideos(prev => [
                  ...prev,
                  file,
                ]);

                setVideoReverseFlags(prev => [
                  ...prev,
                  false,
                ]);
              } else {

                setRecordedVideos(prev => [
                  ...prev,
                  file,
                ]);

              }

            };

            recorder.start();

            recorders.push(recorder);

        });

        setMediaRecorders(recorders);

        setIsRecording(true);

        return;
    }

    //
    // ---------------- SINGLE STREAM ----------------
    //
    if (!activeStream) {

        alert("Please start the stream first.");

        return;
    }

    const recorder = new MediaRecorder(activeStream, {
        mimeType: "video/mp4",
    });

    const chunks = [];

    recorder.ondataavailable = (event) => {

        if (event.data.size > 0) {
            chunks.push(event.data);
        }

    };

    recorder.onstop = () => {

        const blob = new Blob(chunks, {
            type: recorder.mimeType,
        });

        const file = new File(
            [blob],
            `recording_${Date.now()}.mp4`,
            {
                type: blob.type,
            }
        );

        const url = URL.createObjectURL(blob);

        const a = document.createElement("a");

        a.href = url;

        a.download = file.name;

        document.body.appendChild(a);

        a.click();

        document.body.removeChild(a);

        URL.revokeObjectURL(url);

      if (scannerMode === "campaign") {

        setCampaignRecordedVideos(prev => [
          ...prev,
          file,
        ]);
        setVideoReverseFlags(prev => [
          ...prev,
          false,
        ]);

      } else {

        setRecordedVideos(prev => [
          ...prev,
          file,
        ]);

      }

    };

    recorder.start();

    setMediaRecorders([recorder]);

    setIsRecording(true);

};
const stopHLSStream = async () => {
    try {
        const response = await fetch(
            API_ADDRESS +
            "/dzis/testStream/hls/?type=hlsStop",
            {
                method: "GET",
            }
        );

        if (!response.ok) {
            throw new Error(
                `Failed to stop HLS stream: ${response.status}`
            );
        }

        console.log("HLS stream stopped on backend");

    } catch (err) {
        console.error(
            "Failed to stop HLS stream:",
            err
        );
    }
};
const stopStreaming = async () => {

    try {

        /*
         * ----------------------------------------
         * Stop backend HLS stream
         * ----------------------------------------
         *
         * We do this for both:
         *
         * 1. Single HLS
         * 2. Multi HLS
         *
         * The backend endpoint is the same.
         */

        if (streamType === STREAM_TYPES.HLS) {
            await stopHLSStream();
        }

        //
        // ----------------------------------------
        // Multi Stream
        // ----------------------------------------
        //

        if (streamSource === STREAM_SOURCES.MULTI || streamSource === STREAM_SOURCES.TEST_RTA) {

            activeStreams.forEach((stream) => {

                if (!stream) return;

                stream
                    .getTracks()
                    .forEach((track) => track.stop());

            });

            videoRefs.current.forEach((ref) => {

                if (!ref.current) return;

                ref.current.pause();

                ref.current.srcObject = null;

                ref.current.removeAttribute("src");

                ref.current.load();

            });

            setActiveStreams([]);

            setActiveStream(null);

        }

        //
        // ----------------------------------------
        // Single Stream
        // ----------------------------------------
        //

        else {

            if (activeStream) {

                activeStream
                    .getTracks()
                    .forEach((track) => track.stop());

                setActiveStream(null);
            }

            if (videoRef.current) {

                videoRef.current.pause();

                videoRef.current.srcObject = null;

                videoRef.current.removeAttribute("src");

                videoRef.current.load();

            }

        }

        //
        // ----------------------------------------
        // WebRTC
        // ----------------------------------------
        //

        if (peerConnectionRef.current) {

            peerConnectionRef.current.close();

            peerConnectionRef.current = null;

        }

        //
        // ----------------------------------------
        // Single HLS
        // ----------------------------------------
        //

        if (hlsRef.current) {

            hlsRef.current.destroy();

            hlsRef.current = null;

        }

        //
        // ----------------------------------------
        // Multi HLS
        // ----------------------------------------
        //

        if (hlsRefs.current.length) {

            hlsRefs.current.forEach((hls) => {

                if (hls) {
                    hls.destroy();
                }

            });

            hlsRefs.current = [];

        }

        activeStreamRef.current = null;

        setIsStreaming(false);

    } catch (err) {

        console.error(
            "Error stopping stream:",
            err
        );

    }
};
const stopRecording = () => {

    try {

        mediaRecorders.forEach((recorder) => {

            if (
                recorder &&
                recorder.state === "recording"
            ) {
                recorder.stop();
            }

        });

        setMediaRecorders([]);

        setIsRecording(false);

        console.log("Recording Stopped");

    }
    catch (err) {

        console.error(err);

    }

};
const stitchRecording = async () => {
if (isRecording) {

    stopRecording();

}
  try {

    setViewerMode("stitching");

    if (scannerMode === "campaign") {
      const formData = new FormData();

// Determine which videos should be sent to the API.
// Single Video -> only the latest recorded video.
// Normal -> all recorded videos.
const videosToStitch = singleVideoDzi
    ? campaignRecordedVideos.slice(-1)
    : campaignRecordedVideos;

videosToStitch.forEach((file, index) => {
    // Video
    formData.append(
        `video${index}`,
        file
    );

    // Frame Skipping
    formData.append(
        `frameSkippingNumber${index}`,
        campaignFrameSkip
    );

    // Reverse
    // For Single Video, use the checkbox value for the latest video.
    // For Full DZI, use the stored reverse flag for each video.
    const originalIndex = singleVideoDzi
        ? campaignRecordedVideos.length - 1
        : index;

    const reverse = singleVideoDzi
        ? reverseSingleVideo
        : videoReverseFlags[originalIndex] || false;

    formData.append(
        `reverse${index}`,
        reverse
    );
});

// Store the reverse selection for the latest video.
// This keeps campaignRecordedVideos untouched while maintaining
// reverse information separately.
if (
    singleVideoDzi &&
    campaignRecordedVideos.length > 0
) {
    const latestIndex =
        campaignRecordedVideos.length - 1;

    setVideoReverseFlags(prev => {
        const updated = [...prev];
        updated[latestIndex] = reverseSingleVideo;
        return updated;
    });
}

formData.append(
    "direction",
    videoDirection
);

formData.append(
    "dzi_meta_data",
    2
);

formData.append(
    "new_dzi_name",
    dziName
);

formData.append(
    "row_val",
    rowVal
);

formData.append(
    "col_val",
    ColStringToNumber(colVal)
);

let selectedCampaignName = "";

if (!debugMode) {
    selectedCampaignName =
        selectedCampaign.name;
}

formData.append(
    "campaign_name",
    selectedCampaignName
);

formData.append(
    "debug_mode",
    debugMode
);

const response = await fetch(
    API_ADDRESS + "/dzis/create",
    {
        method: "POST",
        body: formData,
    }
);

if (!response.ok) {
    throw new Error(
        "Failed to create DZI"
    );
}

const data = await response.json();

if (!data?.dzi_image) {
    throw new Error(
        "No DZI returned"
    );
}

// Stop the stream after DZI is created
await stopStreaming();
setAnnotationData({
    selectedCampaignName:
        selectedCampaign.name,

    tileSources: [
        {
            name: data.folder_name,
            dzi_info: data,
        },
    ],

    singleDziMode: true,
});

setViewerMode("dzi");
setMode("stitch");

return;
//       const formData = new FormData();

//       // Videos
//       campaignRecordedVideos.forEach((file, index) => {
//         formData.append(`video${index}`, file);
//       });

//       // Frame Skipping
//       campaignRecordedVideos.forEach((_, index) => {
//         formData.append(
//           `frameSkippingNumber${index}`,
//           campaignFrameSkip
//         );
//       });

//       // Reverse
//       campaignRecordedVideos.forEach((_, index) => {
//         formData.append(
//           `reverse${index}`,
//           false
//         );
//       });

//       formData.append(
//     "direction",
//     videoDirection
// );

//       formData.append(
//         "dzi_meta_data",
//         2
//       );

//       formData.append(
//         "new_dzi_name",
//         dziName
//       );

//       formData.append(
//         "row_val",
//         rowVal
//       );

//       formData.append(
//         "col_val",
//         ColStringToNumber(colVal)
//       );

//       let selectedCampaignName = "";

//       if (!debugMode) {
//         selectedCampaignName =
//           selectedCampaign.name;
//       }

//       formData.append(
//         "campaign_name",
//         selectedCampaignName
//       );

//       formData.append(
//         "debug_mode",
//         debugMode
//       );

//       const response = await fetch(
//         API_ADDRESS + "/dzis/create",
//         {
//           method: "POST",
//           body: formData,
//         }
//       );

//       if (!response.ok) {
//         throw new Error(
//           "Failed to create DZI"
//         );
//       }

//       const data =
//         await response.json();

//       if (!data?.dzi_image) {
//         throw new Error(
//           "No DZI returned"
//         );
//       }

//       setAnnotationData({
//         selectedCampaignName:
//           selectedCampaign.name,

//         tileSources: [
//           {
//             name: data.folder_name,
//             dzi_info: data,
//           },
//         ],

//         singleDziMode: true,
//       });

//       setViewerMode("dzi");

//       setMode("stitch");

//       return;
    }

    // --------------------------
    // Existing Add.js workflow
    // --------------------------

    const data =
      await handleRecordStitch(
        recordedVideos,
        frameSkip
      );

    setAnnotationData({
      selectedCampaignName:
        selectedCampaign.name,

      tileSources: [
        {
          name: data.folder_name,
          dzi_info: data,
        },
      ],

      singleDziMode: true,
    });

    setViewerMode("dzi");

    setMode("stitch");

  } catch (err) {

    console.error(err);

    setViewerMode("video");

    setMode("recording");

  }
};
const clearAll = () => {
    try {

        //
        // Stop recording first
        //
        if (isRecording) {

            stopRecording();

        }

        //
        // Stop every stream
        //
        stopStreaming();

        //
        // Clear Viewer
        //
        setAnnotationData(null);

        setRecordedChunks([]);

        //
        // Reset Fullscreen
        //
        setFullscreenIndex(null);

        setIsFullscreen(false);

        //
        // Reset DZI Viewer
        //
        setViewerMode("video");
        console.log("setMode recording")
        setMode("stopped");

        //
        // Clear Recorded Files
        //
        if (scannerMode === "campaign") {

            setCampaignRecordedVideos([]);

        }
        else {

            setRecordedVideos([]);

        }
        setVideoReverseFlags([]);
setSingleVideoDzi(false);
setReverseSingleVideo(false);

    }
    catch (err) {

        console.error(err);

    }

};
useEffect(() => {
    if (useCustomPosition && customPosition) {
        const [row, col] = customPosition.split("_");

        setRowVal(Number(row));
        setColVal(col);
        setDziName(customPosition);
    } else if (!useCustomPosition) {
        setDziName(`${rowVal}_${colVal}`);
    }
}, [rowVal, colVal, customPosition, useCustomPosition]);
  return (<div className="BridgePylonRecorderWrapper">

  {scannerMode === "campaign" && (
    <div className="frame-skip-panel">

      <label>Frame Skip</label>

      <input
        type="number"
        min={10}
        value={campaignFrameSkip}
        onChange={(e) =>
          setCampaignFrameSkip(Number(e.target.value))
        }
      />

    </div>
  )}

    <div className="BridgePylonRecorder">
      
    <main className="instrument">
      <div className="corner screw tl" />
      <div className="corner screw tr" />
      <div className="corner screw bl" />
      <div className="corner screw br" />

      <header className="topbar">
        <div className="brand">
          <Building2 size={48} />
          <div>
            <h1>BRIDGE/PIER PILE SCANNER</h1>
            <p>UNDERWATER SURFACE MAPPING SYSTEM</p>
          </div>
        </div>

        <div className="status-row">
          <StatusLed label="ROBOT LINK" />
          <StatusLed label="CAMERA" />
          <StatusLed label="IMU / DVL" />
          <StatusLed label="STORAGE" />
        </div>

        <div className="battery">
          <span>BATTERY</span>
          <div className="battery-cells">
            <i /><i /><i /><i /><i /><i className="dim" /><i className="dim" />
          </div>
          <b>87%</b>
        </div>
      </header>

      <div className="main-panel">
        <aside className="left-panel">
          <h2>SCAN CONTROL</h2>
          <select
    aria-label="Stream source"
    value={streamSource}
    onChange={(e) => setStreamSource(e.target.value)}
>

    {/* <option value="test">Test Stream</option> */}
    <option value="multi">Multi Stream</option>
    <option value="test_rta">Test Stream Rta</option>
    <option value="camera">Camera</option>

    {/* <option value="test_stream1">Test Stream 1</option> */}
    {/* <option value="test_stream2">Test Stream 2</option> */}
    {/* <option value="test_stream3">Test Stream 3</option> */}
    {/* <option value="test_stream4">Test Stream 4</option> */}
</select>
{streamSource === STREAM_SOURCES.TEST_RTA && (
    <>
        <label className="show-live-stream">
            <input
                type="checkbox"
                checked={showLiveStream}
                onChange={(e) =>
                    setShowLiveStream(e.target.checked)
                }
            />
            Show Live Stream
        </label>

        <div className="stream-type-selector">
            <label htmlFor="scanner-rta-type">Derived RTA Stream</label>

            <select
                id="scanner-rta-type"
                value={rtaStreamType}
                onChange={(e) =>
                    setRtaStreamType(e.target.value)
                }
                disabled={isStreaming}
            >
                <option value={RTA_STREAM_OPTIONS.TEST_RTA_STREAM1}>
                    Test-RTA Stream 1
                </option>

                <option value={RTA_STREAM_OPTIONS.TEST_RTA_STREAM2}>
                    Test-RTA Stream 2
                </option>

                <option value={RTA_STREAM_OPTIONS.TEST_RTA_STREAM3}>
                    Test-RTA Stream 3
                </option>

                <option value={RTA_STREAM_OPTIONS.TEST_RTA_STREAM4}>
                    Test-RTA Stream 4
                </option>
            </select>
        </div>
    </>
)}
{
    streamSource === STREAM_SOURCES.MULTI && (

        <>

            <select
                aria-label="Number of streams"
                value={numberOfStreams}
                onChange={(e) =>
                    setNumberOfStreams(
                        Number(e.target.value)
                    )
                }
            >

                {numberOfStreamsOptions.map(value => (

                    <option
                        key={value}
                        value={value}
                    >
                        {value} Streams
                    </option>

                ))}

            </select>

            <select
                value={streamsPerRow}
                onChange={(e) =>
                    setStreamsPerRow(
                        Number(e.target.value)
                    )
                }
            >

                {Array.from(
                    { length: numberOfStreams },
                    (_, i) => i + 1
                ).map(value => (

                    <option
                        key={value}
                        value={value}
                    >
                        {value} / Row
                    </option>

                ))}

            </select>
<div className="stream-type-selector">
    <label htmlFor="scanner-stream-type">Stream Type</label>
<select
    id="scanner-stream-type"
    value={streamType}
    onChange={(e) => setStreamType(e.target.value)}
    disabled={isStreaming}
>
    {/* <option value={STREAM_TYPES.S3}>S3</option>
    <option value={STREAM_TYPES.HLS}>HLS</option> */}

    <option value={STREAM_TYPES.TEST_STREAM1}>Test Stream 1</option>
    <option value={STREAM_TYPES.TEST_STREAM2}>Test Stream 2</option>
    <option value={STREAM_TYPES.TEST_STREAM3}>Test Stream 3</option>
    <option value={STREAM_TYPES.TEST_STREAM4}>Test Stream 4</option>
    <option value={STREAM_TYPES.p}>OutLand</option>
        <option value={STREAM_TYPES.DTG3}>DTG3</option>
        <option value={STREAM_TYPES.TEMP}>temp</option>
    
    {/*  */}
</select>
</div>
        </>

    )
}


          <PhysicalButton
    type="dark"
    label={
        isStreaming
            ? "STOP STREAM"
            : "START STREAM"
    }
    icon={<Power size={38} />}
onClick={() => {
    if (isStreaming) {
        stopStreaming();
    } else {
        setAnnotationData(null);
        setViewerMode("video");
        // setMode("recording");
        setShouldStartStream(true);
    }
}}
/>


{/* here check for mode == stopped or mode==stitch mode.slice 0,2 == "st" */}

{mode.slice(0, 2) === "st" && (<PhysicalButton
    type={isRecording ? "recording" : "record"}
    label="RECORD"
    icon={<span className="record-dot" />}
    onClick={() => {
        if (!isStreaming) {
            alert("Please start the stream first.");
            return;
        }

        setAnnotationData(null);
        setViewerMode("video");
        setMode("recording");
        setIsRecording(true);
        startRecording();
    }}
/>
)
}
         {mode === "recording" &&(   <PhysicalButton
              label="STOP RECORDING"
              icon={<Square size={35} fill="currentColor" />}
              onClick={() => {

                setMode("stopped");

                stopRecording()
              }}
            />
         )}
         
            <div className="recording-options">
              <label>
                <input
                  type="checkbox"
                  checked={singleVideoDzi}
                  onChange={(e) => {
                    setSingleVideoDzi(e.target.checked);

                    if (!e.target.checked) {
                      setReverseSingleVideo(false);
                    }
                  }}
                />
                Single Video
              </label>

              <label>
                <input
                  type="checkbox"
                  checked={reverseSingleVideo}
                  disabled={!singleVideoDzi}
                  onChange={(e) =>
                    setReverseSingleVideo(e.target.checked)
                  }
                />
                Reverse
              </label>
              {/* add here a label of the number of videos recorded , ie: Videos Recorded: 5, suding a variable where videos are being stored videos.length */}
              <p>Videos Recorded: {campaignRecordedVideos.length}</p>
            </div>

          <PhysicalButton
            type="stitch"
            // label="STOP RECORDING & STITCH"
            label="Create Mosaic"
            icon={
              <div className="combo-icon">
                <Square size={28} fill="currentColor" />
                <span>+</span>
                <Grid3X3 size={34} />
              </div>
            }
            onClick={stitchRecording}
          />

          <PhysicalButton
            type="clear"
            label="CLEAR (RESET)"
            icon={<RotateCcw size={52} />}
            onClick={clearAll}
          />
        </aside>

<MosaicView
    mode={mode}
    viewerMode={viewerMode}
    annotationData={annotationData}
    debugMode={debugMode}
    videoRef={videoRef}
    videoRefs={videoRefs}
    streamConfigs={STREAM_CONFIGS}
    streamsPerRow={streamsPerRow}
    streamSource={streamSource}
    showLiveStream={showLiveStream}
    isFullscreen={isFullscreen}
    setIsFullscreen={setIsFullscreen}
    fullscreenIndex={fullscreenIndex}
    setFullscreenIndex={setFullscreenIndex}
/>
 <aside className="right-panel">
  <h2>POSITION SETUP</h2>
<label className="custom-position-toggle">
  <input
    type="checkbox"
    checked={useCustomPosition}
    onChange={(e) => setUseCustomPosition(e.target.checked)}
  />
  Custom Input
</label>

{useCustomPosition ? (
  <div className="custom-position-input">
    <label>BENT + ROW</label>
    <input
      type="text"
      value={customPosition}
      onChange={(e) => setCustomPosition(e.target.value)}
      placeholder="Enter Bent + Row"
    />
  </div>
) : (
  <>
    <RotarySelector
      title="BENT (COLUMN)"
      value={colVal}
      values={Array.from(
        { length: 26 * 27 },
        (_, i) => ({
          value: ColNumberToString(i),
          label: ColNumberToString(i),
        })
      )}
      onChange={(value) => setColVal(value)}
      actionLabel="SELECT BENT"
    />

    <RotarySelector
      title="ROW"
      value={rowVal}
      values={Array.from(
        { length: 1000 },
        (_, i) => ({
          value: i,
          label: i,
        })
      )}
      onChange={(value) => setRowVal(Number(value))}
      actionLabel="SELECT ROW"
    />
  </>
)}
  <section className="position-card">

    <h3>CURRENT POSITION</h3>

    <p>
      <span>BENT:</span>
      <b>{colVal}</b>
    </p>

    <p>
      <span>ROW:</span>
      <b>{rowVal}</b>
    </p>

    <p>
      <span>DEPTH:</span>
      <b>18.4 m</b>
    </p>

  </section>

</aside>
      </div>

      <footer className="telemetry">
        <div><span>TIME / DATE</span><b>10:42:18</b><b>2025-05-20</b></div>
        <div><span>ROBOT STATUS</span><b className="green">CONNECTED</b></div>
        <div><span>SPEED</span><b>0.18 m/s</b></div>
        <div><span>HEADING</span><b>182°</b></div>
        <div className="compass"><Navigation size={36} /><small>S</small></div>
        <div><span>ALTITUDE</span><b>1.2 m</b></div>
        <div><span>STORAGE</span><b>1.24 TB FREE</b></div>
        <button><Sun /></button>
        <button><Settings /></button>
        <button
  className="power"
  onClick={onClose}
>
  <Power />
</button>
      </footer>
    </main>
    </div>
    </div>
  );

}
export default BridgePylonRecorder;
