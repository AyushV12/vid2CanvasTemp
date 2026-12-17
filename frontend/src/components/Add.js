import React, { useState, useEffect } from "react";
import "./Add.css";
import { AppBar, Box, Typography, FormControl, IconButton, InputLabel, Select, MenuItem, TextField, Toolbar, Checkbox, Button } from "@mui/material";
import ArrowBackIcon from "@mui/icons-material/ArrowBack";
import { API_ADDRESS, CAMPAIGN_ADDRESS, ColStringToNumber, VIEWER_ADDRESS } from "../common";
import BridgePylonRecorder from "./BridgePylonScanner";
const DIRECTION_ARRAY = ["Down to Up", "Left to Right"]
const DZI_META_DATA_ARRAY = ["Csv", "Full Length", "Frame Skipping", "Single Csv", "Extract Csv"]

const Add = ({ setScreenAddress, selectedCampaign, handleAddDzi, rowVal, colVal, dziName, debugMode, setDebugMode, setSingleDziMode }) => {
  const [videoStreams, setVideoStreams] = useState(1);
  const [videoDirection, setVideoDirection] = useState(0);
  const [dziMetaData, setDziMetaData] = useState(0);
  const [timeDistanceLabel, setTimeDistanceLabel] = useState("Time-Distance File");
  const [uploadedVideos, setUploadedVideos] = useState({});
  const [uploadedCSVs, setUploadedCSVs] = useState({});
  const [uploadedZip, setUploadedZip] = useState({});
  const [sourceFolder, setSourceFolder] = useState("");
  const [recordFolder, setRecordFolder] = useState("");
const [recordFrameSkip, setRecordFrameSkip] = useState(10);
const [recordedVideos, setRecordedVideos] = useState([]);
  const [fullStructureLengths, setFullStructureLengths] = useState({});
  const [frameSkippingNumbers, setFrameSkippingNumbers] = useState({ 0: 10 });
  const [frameLengths, setframeLengths] = useState({});
  const [offsetValues, setOffsetValues] = useState(Object.fromEntries(Array.from({ length: 8 }, (_, i) => [(i).toString(), 0])));
  const [isVideoReverse, setIsVideoReverse] = useState(
    Object.fromEntries(Array.from({ length: 8 }, (_, i) => [(i).toString(), false]))
  );
  const [processing, setProcessing] = useState(false);

  useEffect(() => {
    const checkTools = async () => {
      console.log('checkTools started')
      try {
        const res = await fetch(API_ADDRESS + "/check-tools");
        const data = await res.json();
        console.log("Tool check results:", data);
      } catch (err) {
        console.error("Failed to check tools:", err);
      }
    };

    checkTools();
  }, []);

  useEffect(() => {
    if (dziMetaData === 0) {
      setTimeDistanceLabel("Time-Distance File");
    } else if (dziMetaData === 1) {
      setTimeDistanceLabel("Full Structure Length");
    }
  }, [dziMetaData])

  const handleVideoUpload = (index, file) => {
    setUploadedVideos((prev) => ({
      ...prev,
      [index]: file,
    }));
  };

  const handleCSVUpload = (index, file) => {
    setUploadedCSVs((prev) => ({
      ...prev,
      [index]: file,
    }));
  };

  const handleFullStructureLength = (index, value) => {
    setFullStructureLengths((prev) => ({
      ...prev,
      [index]: value,
    }));
  };

  const handleFrameSkippingNumber = (index, value) => {
    // Remove non-numeric characters
    let sanitized = value.replace(/\D/g, "");

    // If empty (user cleared field), allow empty state
    if (sanitized === "") {
      setFrameSkippingNumbers((prev) => ({
        ...prev,
        [index]: "",
      }));
      return;
    }

    // Convert to number
    let numberValue = Number(sanitized);
    setFrameSkippingNumbers((prev) => ({
      ...prev,
      [index]: numberValue,
    }));
  };

  const handleFrameLength = (index, value) => {
    setframeLengths((prev) => ({
      ...prev,
      [index]: value,
    }));
  };

  const handleOffsetValue = (index, value) => {
    setOffsetValues((prev) => ({
      ...prev,
      [index]: value,
    }));
  };

  const handleVideoReverse = (index, e) => {
    setIsVideoReverse((prev) => ({
      ...prev,
      [index]: e.target.checked,
    }));
  };

  const allFrameSkippingMin = Object.values(frameSkippingNumbers).every((val) => Number(val) >= 10);
  const folderMode = videoStreams === -1;
const recordMode = videoStreams === 0;
const uploadMode = videoStreams > 0;
const allFieldsSet =
  !folderMode &&
  Object.keys(uploadedVideos).length === videoStreams &&
  (
    dziMetaData === 2
      ? Object.keys(frameSkippingNumbers).length === videoStreams &&
        allFrameSkippingMin
      : dziMetaData === 1
      ? Object.keys(fullStructureLengths).length === videoStreams
      : dziMetaData === 3
      ? Object.keys(uploadedCSVs).length === 1 &&
        Object.keys(frameLengths).length === 1
      : dziMetaData === 4
      ? true
      : Object.keys(uploadedCSVs).length === videoStreams
  ) &&
  (
    dziMetaData !== 2 && dziMetaData !== 3
      ? Object.keys(frameLengths).length === videoStreams
      : true
  );
const allFieldsSetFolder =
  folderMode &&
  dziMetaData === 2 &&
  sourceFolder.trim() !== "" &&
  Number(frameSkippingNumbers[0]) >= 10;
const allFieldsSetRecord =
  recordFolder.trim() !== "" &&
  recordFrameSkip >= 10 &&
  recordedVideos.length > 0;

  const handleSubmit = async () => {
    setProcessing(true);

    const formData = new FormData();
    Object.values(uploadedVideos).forEach((file, index) => {
      formData.append(`video${index}`, file);
    });
    if (dziMetaData === 1) {
      Object.values(fullStructureLengths).forEach((value, index) => {
        formData.append(`fullStructureLength${index}`, value);
      });
    } else {
      if (dziMetaData === 2) {
        Object.values(frameSkippingNumbers).forEach((value, index) => {
          formData.append(`frameSkippingNumber${index}`, value);
        });
      } else {
        if (dziMetaData !== 4) {
          Object.values(uploadedCSVs).forEach((file, index) => {
            formData.append(`csv${index}`, file);
          });
        }
      }
    }
    if (dziMetaData !== 2) {
      Object.values(frameLengths).forEach((value, index) => {
        formData.append(`length${index}`, value);
      });
    }
    if (dziMetaData === 3 ) {
      Object.values(offsetValues).forEach((value, index) => {
        formData.append(`offset${index}`, value);
      });
    }
    Object.values(isVideoReverse).forEach((value, index) => {
      formData.append(`reverse${index}`, value);
    });
    formData.append(`direction`, videoDirection);
    formData.append(`dzi_meta_data`, dziMetaData);
    formData.append(`new_dzi_name`, dziName);
    formData.append(`row_val`, rowVal);
    formData.append(`col_val`, ColStringToNumber(colVal));
    let selectedCampaignName = ""
    if (!debugMode || debugMode === false) {
      selectedCampaignName = selectedCampaign.name
    }
    formData.append(`campaign_name`, selectedCampaignName);
    formData.append(`debug_mode`, debugMode);

    try {
      const response = await fetch(API_ADDRESS + "/dzis/create", {
        method: "POST",
        body: formData,
      });

      if (!response.ok) {
        throw new Error("Failed to process videos");
      }

      const data = await response.json();
      if (data.dzi_image) {
        handleAddDzi(data);
      } else {
        throw new Error("DZI image path not found in response");
      }
    } catch (error) {
      alert("Failed to process videos. Please try again.");
    } finally {
      setProcessing(false);
    }
  };
const handleSubmitFolder = async () => {
  setProcessing(true);

  if (!sourceFolder) {
    alert("Please enter a source folder path.");
    setProcessing(false);
    return;
  }

  const formData = new FormData();

  formData.append("source_folder", sourceFolder);

  if (dziMetaData === 1) {
    Object.values(fullStructureLengths).forEach((value, index) => {
      formData.append(`fullStructureLength${index}`, value);
    });
  } else {
    if (dziMetaData === 2) {
      Object.values(frameSkippingNumbers).forEach((value, index) => {
        formData.append(`frameSkippingNumber${index}`, value);
      });
    } else {
      Object.values(uploadedCSVs).forEach((file, index) => {
        formData.append(`csv${index}`, file);
      });
    }
  }

  if (dziMetaData !== 2) {
    Object.values(frameLengths).forEach((value, index) => {
      formData.append(`length${index}`, value);
    });
  }

  formData.append(`direction`, videoDirection);
  formData.append(`dzi_meta_data`, dziMetaData);
  formData.append(`new_dzi_name`, dziName);
  formData.append(`row_val`, rowVal);
  formData.append(`col_val`, ColStringToNumber(colVal));

  let selectedCampaignName = "";

  if (!debugMode || debugMode === false) {
    selectedCampaignName = selectedCampaign.name;
  }

  formData.append(`campaign_name`, selectedCampaignName);
  formData.append(`debug_mode`, debugMode);
  formData.append("reverse0", false);
  try {
    const response = await fetch(
      API_ADDRESS + "/dzis/createFromFolder",
      {
        method: "POST",
        body: formData,
      }
    );

    if (!response.ok) {
      throw new Error("Failed to process folder");
    }

    const data = await response.json();

    if (data.dzi_image) {
      handleAddDzi(data);
    } else {
      throw new Error("DZI image path not found in response");
    }
  } catch (error) {
    alert("Failed to process folder videos.");
  } finally {
    setProcessing(false);
  }
};
  const handleZipUpload = (file) => {
    setUploadedZip(file);
  };

  const uploadZip = async () => {
    setProcessing(true)
    const formData = new FormData();
    formData.append("zipFile", uploadedZip);

    try {
      const response = await fetch(API_ADDRESS + "/uploadZip", {
        method: "POST",
        body: formData,
      });

      if (!response.ok) {
        throw new Error("Failed to upload ZIP file");
      }

      const data = await response.json();
      if (data.dzi_image) {
        setSingleDziMode(true);
        setScreenAddress(VIEWER_ADDRESS);
      } else {
        throw new Error("DZI image path not found in response");
      }
    } catch (error) {
      alert("Upload failed");
    } finally {
      setProcessing(false);
    }
  };
const handleRecordStitch = async (
  recordedVideos,
  frameSkip
) => {

  const formData = new FormData();

  // SAME AS uploadedVideos
  recordedVideos.forEach((file, index) => {
    formData.append(`video${index}`, file);
  });

  // SAME AS frameSkippingNumbers
  recordedVideos.forEach((_, index) => {
    formData.append(
      `frameSkippingNumber${index}`,
      frameSkip
    );
  });

  // SAME AS isVideoReverse
  recordedVideos.forEach((_, index) => {
    formData.append(
      `reverse${index}`,
      false
    );
  });

  // SAME AS handleSubmit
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

  if (!debugMode || debugMode === false) {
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

  console.log(
    "========== RECORD CREATE REQUEST =========="
  );

  for (const pair of formData.entries()) {
    console.log(
      pair[0],
      pair[1]
    );
  }

  console.log(
    "==========================================="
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
      `Failed to process videos (${response.status})`
    );
  }

  const data = await response.json();

  if (!data?.dzi_image) {
    throw new Error(
      "DZI image path not found in response"
    );
  }

  return data;
};
  return (
    <Box sx={{ height: "100vh", backgroundColor: "#f9f9f9", fontFamily: "Arial, sans-serif" }}>
      <AppBar position="static" color="primary">
        <Toolbar>
          <IconButton edge="start" color="inherit" onClick={() => {
            setDebugMode(false);
            setScreenAddress(CAMPAIGN_ADDRESS);
          }}>
            <ArrowBackIcon />
          </IconButton>
          <Typography variant="h5" sx={{ color: "white", fontWeight: "bold", ml: 1 }}>
            Add New DZI
          </Typography>
        </Toolbar>
      </AppBar>
      <Box
        sx={{
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          justifyContent: "flex-start",
          height: "100vh",
          backgroundColor: "#f9f9f9",
          fontFamily: "Arial, sans-serif",
          padding: 5,
        }}
      >
        {/* Top Selectors Row */}
        <Box
          sx={{
            display: "flex",
            flexDirection: "row",
            gap: 4,
            mb: 4,
            padding: 1,
          }}
        >
          {/* Video Streams Selector */}
          <Box sx={{
            display: "flex",
            flexDirection: "column",
            alignItems: "center",
            padding: 1,
          }}>
            <Typography variant="h5" sx={{ mb: 2, color: "#333" }}>
              Upload Your Videos
            </Typography>
            <FormControl sx={{ minWidth: 180, mb: 2 }}>
              <InputLabel id="video-streams-label">Number of Video Streams</InputLabel>
              <Select
                labelId="video-streams-label"
                value={videoStreams}
                label="Number of Video Streams"
                onChange={(e) => {
  const selectedValue = Number(e.target.value);

  setVideoStreams(selectedValue);

  setUploadedVideos({});
  setUploadedCSVs({});
  setSourceFolder("");

  setframeLengths({});
  setFullStructureLengths({});
  setFrameSkippingNumbers({ 0: 10 });

  setIsVideoReverse(
    Object.fromEntries(
      Array.from({ length: 8 }, (_, i) => [
        i.toString(),
        false,
      ])
    )
  );
  setRecordFolder("");
setRecordFrameSkip(10);
setRecordedVideos([]);
}}
              >
                
<MenuItem value={-1}>
  Folder
</MenuItem>

<MenuItem value={0}>
  Record
</MenuItem>
{[1, 2, 3, 4, 5, 6, 7, 8].map((value) => (
  <MenuItem key={value} value={value}>
    {value}
  </MenuItem>
))}
              </Select>
            </FormControl>
          </Box>

          {/* Video Direction Selector */}
          <Box sx={{
            display: "flex",
            flexDirection: "column",
            alignItems: "center",
            padding: 1,
          }}>
            <Typography variant="h5" sx={{ mb: 2, color: "#333" }}>
              Set Video Direction
            </Typography>
            <FormControl sx={{ minWidth: 180, mb: 2 }}>
              <InputLabel id="video-direction-label">Video Direction</InputLabel>
              <Select
                labelId="video-direction-label"
                value={videoDirection}
                label="Video Direction"
                onChange={(e) => {
                  setVideoDirection(e.target.value);
                }}
              >
                {DIRECTION_ARRAY.map((value, index) => (
                  <MenuItem key={index} value={index}>
                    {value}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Box>

          {/* DZI Meta Data Selector */}
          <Box sx={{
            display: "flex",
            flexDirection: "column",
            alignItems: "center",
            padding: 1,
          }}>
            <Typography variant="h5" sx={{ mb: 2, color: "#333" }}>
              Set Dzi Meta Data
            </Typography>
            <FormControl sx={{ minWidth: 180, mb: 2 }}>
              <InputLabel id="dzi-meta-data-label">Dzi Meta Data</InputLabel>
              <Select
                labelId="dzi-meta-data-label"
                value={dziMetaData}
                label="Dzi Meta Data"
                onChange={(e) => {
                  setDziMetaData(e.target.value);
                }}
              >
                {DZI_META_DATA_ARRAY.map((value, index) => (
                  <MenuItem key={index} value={index}>
                    {value}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Box>
        </Box>

        <Box sx={{
          display: "flex",
          width: "100%",
          flexDirection: "column",
          justifyContent: "center",
          alignItems: "stretch",
        }
        }>
          {/* Single Csv Header Row */}
          {dziMetaData === 3 &&
            <>
              <Box sx={{
                display: "flex",
                flex: 1,
                flexDirection: "row",
                justifyContent: "center",
                alignItems: "center",
              }}>
                <Box sx={{
                  display: "flex",
                  flex: 1,
                  flexDirection: "row",
                  justifyContent: "center",
                  alignItems: "center",
                }}>
                  <Typography fontWeight="bold">{timeDistanceLabel}</Typography>
                </Box>
                <Box sx={{
                  display: "flex",
                  flex: 1,
                  flexDirection: "row",
                  justifyContent: "center",
                  alignItems: "center",
                }}>
                  <Typography fontWeight="bold">Single Frame Length</Typography>
                </Box>
              </Box>
              <Box sx={{
                display: "flex",
                flex: 1,
                flexDirection: "row",
                justifyContent: "center",
                alignItems: "center",
              }}>
                <Box sx={{
                  display: "flex",
                  flex: 1,
                  flexDirection: "row",
                  justifyContent: "center",
                  alignItems: "center",
                }}>
                  <Box sx={{
                    display: "flex",
                    flex: 1,
                    flexDirection: "row",
                    justifyContent: "center",
                    alignItems: "center",
                  }}>
                    <input
                      type="file"
                      accept=".csv"
                      onChange={(e) => handleCSVUpload(0, e.target.files[0])}
                      style={{
                        display: "flex",
                        flexDirection: "row",
                        justifyContent: "center",
                        alignItems: "center",
                        padding: 1,
                      }}
                    />
                  </Box>
                </Box>
                <Box sx={{
                  display: "flex",
                  flex: 1,
                  flexDirection: "row",
                  justifyContent: "center",
                  alignItems: "center",
                }}>
                  <Box sx={{
                    display: "flex",
                    flexDirection: "row",
                    justifyContent: "center",
                    alignItems: "center",
                  }}>
                    <TextField
                      fullWidth
                      type="number"
                      placeholder="Enter a number"
                      onChange={(e) => handleFrameLength(0, e.target.value)}
                      size="small"
                    />
                  </Box>
                </Box>
              </Box>
              <Box />
            </>
          }
          {/* Header Row */}
          <Box sx={{
            display: "flex",
            flex: 1,
            flexDirection: "row",
            justifyContent: "center",
            alignItems: "center",
          }}>
            <Box sx={{
              display: "flex",
              flex: 1,
              flexDirection: "row",
              justifyContent: "center",
              alignItems: "center",
            }}>
              <Typography fontWeight="bold">Video File</Typography>
            </Box>
            {dziMetaData === 2 ?
              <Box sx={{
                display: "flex",
                flex: 1,
                flexDirection: "row",
                justifyContent: "center",
                alignItems: "center",
              }}>
                <Typography fontWeight="bold">Number of Frames Skipped (Min 10)</Typography>
              </Box> :
              <>
                {dziMetaData !== 3 &&
                  <>
                    {dziMetaData !== 4 &&
                      <Box sx={{
                        display: "flex",
                        flex: 1,
                        flexDirection: "row",
                        justifyContent: "center",
                        alignItems: "center",
                      }}>
                        <Typography fontWeight="bold">{timeDistanceLabel}</Typography>
                      </Box>
                    }
                    <Box sx={{
                      display: "flex",
                      flex: 1,
                      flexDirection: "row",
                      justifyContent: "center",
                      alignItems: "center",
                    }}>
                      <Typography fontWeight="bold">Single Frame Length</Typography>
                    </Box>
                  </>
                }
                {dziMetaData === 3 &&
                  <>
                    <Box sx={{
                      display: "flex",
                      flex: 1,
                      flexDirection: "row",
                      justifyContent: "center",
                      alignItems: "center",
                    }}>
                      <Typography fontWeight="bold">Offsets</Typography>
                    </Box>
                  </>
                }
              </>
            }
            {/* Reverse Video Code */}
            <Box sx={{
              display: "flex",
              flex: 1,
              flexDirection: "row",
              justifyContent: "center",
              alignItems: "center",
            }}>
              <Typography fontWeight="bold">Reverse Video</Typography>
            </Box>
          </Box>

          {/* Body Rows */}
          {folderMode ? (

  <Box
    sx={{
      display: "flex",
      flex: 1,
      flexDirection: "row",
      justifyContent: "center",
      alignItems: "center",
    }}
  >
    {/* Folder Path */}
    <Box
      sx={{
        display: "flex",
        flex: 1,
        flexDirection: "row",
        justifyContent: "center",
        alignItems: "center",
      }}
    >
      <TextField
        fullWidth
        label="Folder Path"
        placeholder="Choose or enter folder path"
        value={sourceFolder}
        onChange={(e) => setSourceFolder(e.target.value)}
        size="small"
      />
    </Box>

    {dziMetaData === 2 ? (
      <Box
        sx={{
          display: "flex",
          flex: 1,
          justifyContent: "center",
          alignItems: "center",
        }}
      >
        <TextField
          fullWidth
          type="number"
          placeholder="Frames Skipped"
          onChange={(e) =>
            handleFrameSkippingNumber(0, e.target.value)
          }
          size="small"
        />
      </Box>
    ) : (
      <>
        {dziMetaData === 1 ? (
          <Box
            sx={{
              display: "flex",
              flex: 1,
              justifyContent: "center",
              alignItems: "center",
            }}
          >
            <TextField
              fullWidth
              type="number"
              placeholder="Full Structure Length"
              onChange={(e) =>
                handleFullStructureLength(0, e.target.value)
              }
              size="small"
            />
          </Box>
        ) : (
          <>
            {dziMetaData === 0 && (
              <Box
                sx={{
                  display: "flex",
                  flex: 1,
                  justifyContent: "center",
                  alignItems: "center",
                }}
              >
                <input
                  type="file"
                  accept=".csv"
                  onChange={(e) =>
                    handleCSVUpload(0, e.target.files[0])
                  }
                />
              </Box>
            )}
          </>
        )}

        {dziMetaData !== 3 && (
          <Box
            sx={{
              display: "flex",
              flex: 1,
              justifyContent: "center",
              alignItems: "center",
            }}
          >
            <TextField
              fullWidth
              type="number"
              placeholder="Frame Length"
              onChange={(e) =>
                handleFrameLength(0, e.target.value)
              }
              size="small"
            />
          </Box>
        )}
      </>
    )}
  </Box>

) : recordMode ? (

  <Box
    sx={{
      display: "flex",
      flexDirection: "column",
      width: "100%",
      gap: 2,
    }}
  >
    <Box
      sx={{
        display: "flex",
        gap: 2,
      }}
    >
      <TextField
        fullWidth
        label="Recording Folder"
        value={recordFolder}
        onChange={(e) =>
          setRecordFolder(e.target.value)
        }
        size="small"
      />

      <TextField
        fullWidth
        type="number"
        label="Frame Skip Count"
        value={recordFrameSkip}
        onChange={(e) =>
          setRecordFrameSkip(
            Number(e.target.value)
          )
        }
        size="small"
      />
    </Box>

  <BridgePylonRecorder
  recordFolder={recordFolder}
  frameSkip={recordFrameSkip}
  recordedVideos={recordedVideos}
  setRecordedVideos={setRecordedVideos}
  handleRecordStitch={handleRecordStitch}
  debugMode={debugMode}
  selectedCampaign={selectedCampaign}
/>
  </Box>

) : (
  Array.from({ length: videoStreams }).map((_, index) => (
    <Box
      key={index}
      sx={{
        display: "flex",
        flex: 1,
        flexDirection: "row",
        justifyContent: "center",
        alignItems: "center",
      }}
    >
      {/* Video Upload */}
      <Box
        sx={{
          display: "flex",
          flex: 1,
          flexDirection: "row",
          justifyContent: "center",
          alignItems: "center",
        }}
      >
        <input
          type="file"
          accept="video/*"
          onChange={(e) =>
            handleVideoUpload(index, e.target.files[0])
          }
        />
      </Box>

      {dziMetaData === 2 ? (
        // Frame Skipping
        <Box sx={{ flex: 1 }}>
          <TextField
            fullWidth
            type="number"
            placeholder="Enter a number"
            onChange={(e) =>
              handleFrameSkippingNumber(index, e.target.value)
            }
            size="small"
          />
        </Box>
      ) : dziMetaData === 1 ? (
        // Full Structure Length
        <Box sx={{ flex: 1 }}>
          <TextField
            fullWidth
            type="number"
            placeholder="Enter a number"
            onChange={(e) =>
              handleFullStructureLength(index, e.target.value)
            }
            size="small"
          />
        </Box>
      ) : (
        <>
          {/* CSV */}
          {dziMetaData !== 4 && (
            <Box
              sx={{
                display: "flex",
                flex: 1,
                justifyContent: "center",
                alignItems: "center",
              }}
            >
              <input
                type="file"
                accept=".csv"
                onChange={(e) =>
                  handleCSVUpload(index, e.target.files[0])
                }
              />
            </Box>
          )}

          {/* Offset for Single CSV */}
          {dziMetaData === 3 && (
            <Box
              sx={{
                display: "flex",
                flex: 1,
                justifyContent: "center",
                alignItems: "center",
              }}
            >
              <TextField
                fullWidth
                type="number"
                defaultValue={0}
                onChange={(e) =>
                  handleOffsetValue(index, e.target.value)
                }
                size="small"
              />
            </Box>
          )}

          {/* Frame Length */}
          {dziMetaData !== 3 && (
            <Box
              sx={{
                display: "flex",
                flex: 1,
                justifyContent: "center",
                alignItems: "center",
              }}
            >
              <TextField
                fullWidth
                type="number"
                placeholder="Enter a number"
                onChange={(e) =>
                  handleFrameLength(index, e.target.value)
                }
                size="small"
              />
            </Box>
          )}
        </>
      )}
    </Box>
  ))
)


}

        </Box>

        {/* Submit Button or Spinner */}
     {processing ? (
  <Box className="spinner" />
) : folderMode ? (
<Button
  variant="contained"
  onClick={handleSubmitFolder}
  disabled={!allFieldsSetFolder}
  sx={{
    mt: 3,
    px: 4,
    width: "100%",
    backgroundColor: allFieldsSetFolder
      ? "#28a745"
      : "#d3d3d3",
    "&:disabled": {
      backgroundColor: "#d3d3d3",
      color: "#666",
    },
  }}
>
  Create DZI from Folder
</Button>
) : (
  <Button
    variant="contained"
    color="primary"
    onClick={handleSubmit}
    disabled={!allFieldsSet}
    sx={{
      mt: 3,
      px: 4,
      backgroundColor: allFieldsSet
        ? "#007bff"
        : "#aaa",
      cursor: allFieldsSet
        ? "pointer"
        : "not-allowed",
      "&:disabled": {
        backgroundColor: "#aaa",
      },
    }}
  >
    Submit
  </Button>
)}
        {false && 
        <Box
          sx={{
            display: "flex",
            flex: 1,
            flexDirection: "row",
            justifyContent: "center",
            alignItems: "center",
          }}
        >
          <input
            type="file"
            accept=".zip"
            onChange={(e) => handleZipUpload(e.target.files[0])}
            style={{
              display: "flex",
              flexDirection: "row",
              justifyContent: "center",
              alignItems: "center",
              padding: 1,
            }}
          />
        </Box>}
        {/* Upload Button or Spinner */}
        {false && <>
          {processing ? (
            <Box className="spinner" />
          ) : (
            <Button
              variant="contained"
              color="primary"
              onClick={uploadZip}
              sx={{
                mt: 3,
                px: 4,
                backgroundColor: "#007bff",
                cursor: "pointer",
              }}
            >
              Upload DZI Zip
            </Button>
          )}</>}
      </Box>
    </Box>
  );
};

export default Add;
