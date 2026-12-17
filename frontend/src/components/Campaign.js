import React, { useEffect, useRef, useState } from "react";
import {
  AppBar,
  Dialog,
  CircularProgress,
  Toolbar,
  Typography,
  Box,
  Button,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Paper,
  Switch,
  IconButton,
  Modal,
  FormControl,
  Select,
  MenuItem,
  TextField,
  FormControlLabel,
  Link
} from "@mui/material";
import ArrowBackIcon from "@mui/icons-material/ArrowBack";
import AddIcon from "@mui/icons-material/Add";
import RemoveIcon from "@mui/icons-material/Remove";
import { ADD_NEW_DZI_ADDRESS, API_ADDRESS, HOME_ADDRESS, VIEWER_ADDRESS, ColStringToNumber, ColNumberToString } from "../common";
import BridgePylonScanner from "./BridgePylonScanner";
const Campaign = ({ refresher, setScreenAddress, selectedCampaign, selectedDzi, setSelectedDzi, fetchCampaigns, rowVal, setRowVal, colVal, setColVal, dziName, setDziName, setSingleDziMode, debugMode }) => {
  const fileInputRef = useRef(null);
  const [addEditDziModal, setAddEditDziModal] = useState(false);
  const [csvInfoModal, setCsvInfoModal] = useState(false);
  const [dzis, setDzis] = useState(selectedCampaign.dzis);
  const [editDziMode, setEditDziMode] = useState(false);
  const [newEditName, setNewEditName] = useState(null);
  const [customMode, setCustomMode] = useState(null);
  const [exportImportOn, setExportImportOn] = useState(false);
// ---------- Direct Scanner Workflow ----------
const [scannerOpen, setScannerOpen] = useState(false);
const [scannerMode, setScannerMode] = useState("campaign");



	useEffect(() => {
		setDzis(selectedCampaign.dzis);
    if (newEditName) {
      setSelectedDzi(selectedCampaign.dzis.filter((dzi) => dzi.name === newEditName));  
    }
    setNewEditName(null);
	}, [selectedCampaign])

  const handleSelect = (dzi) => {
    if (selectedDzi && selectedDzi.name === dzi.name) {
      setRowVal(0);
      setColVal(0);
      setDziName("");
    } else {
      setRowVal(dzi.dzi_info.row_val)
      setColVal(ColNumberToString(dzi.dzi_info.col_val))
      setDziName(dzi.name)
    }
    setSelectedDzi(selectedDzi === null ? dzi : selectedDzi.name === dzi.name ? null : dzi);
  };

  const downloadDziZip = () => {
    fetch(`${API_ADDRESS}/downloadZip?name=${selectedDzi.name}`)
    .then(res => res.blob())
    .then(blob => {
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `${selectedDzi.name}.zip`; // optional override
      document.body.appendChild(a);
      a.click();
      a.remove();
    });
  }

	const handleDeleteDzi = async () => {
    const formData = new FormData();
    formData.append(`dzi_name`, selectedDzi.name);
    formData.append(`campaign_name`, selectedCampaign.name);
		try {
			const response = await fetch(API_ADDRESS+"/dzis/delete", {
				method: "POST",
				body: formData,
			});
	
			if (!response.ok) {
				throw new Error("Failed to delete dzi");
			}
	
			const data = await response.json();
			if (data) {
				fetchCampaigns();
			} else {
				throw new Error("DZI folder path not found in response");
			}
		} catch (error) {
			alert("Failed to delete dzi. Please try again.");
		}
	}
 
  const increment = (isRow, setter, value, maxVal) => {
    const val = Math.min(value + 1, maxVal);
    if (isRow) {
      setter(val);
    } else {
      setter(ColNumberToString(val));
    }
    if (!editDziMode) {
      if (isRow) { 
        setDziName(val + "_" + colVal);
      } else {
        setDziName(rowVal + "_" + ColNumberToString(val));
      }
    }
  }

  const decrement = (isRow, setter, value) => {
    const val = Math.max(value - 1, 0);
    if (isRow) {
      setter(val);
    } else {
      setter(ColNumberToString(val));
    }
    if (!editDziMode) {
      if (isRow) {
        setDziName(val + "_" + colVal);
      } else {
        setDziName(rowVal + "_" + ColNumberToString(val));
      }
    }
  }

  const handleAddEditDziModalOpen = (isEditMode) => {
    let custom = false;
    if (rowVal % 1 !== 0 || ColStringToNumber(colVal) % 1 !== 0) {
      custom = true;
    }
    setCustomMode(custom);
    setEditDziMode(isEditMode);
    setAddEditDziModal(true);
  }

  const handleAddEditDziModalClose = () => setAddEditDziModal(false);

  const handleCsvInfoModalOpen = () => {
    setCsvInfoModal(true);
  }

  const handleCsvInfoModalClose = () => {
    setCsvInfoModal(false);
  }

  const handleAddEditDzi = async () => {
    if (editDziMode === false) {
      setScreenAddress(ADD_NEW_DZI_ADDRESS)
    } else {
      const formData = new FormData();
      formData.append(`dzi_name`, selectedDzi.name);
      formData.append(`new_dzi_name`, dziName);
      formData.append(`row_val`, rowVal);
      formData.append(`col_val`, ColStringToNumber(colVal));
      formData.append(`campaign_name`, selectedCampaign.name);

      try {
        const response = await fetch(API_ADDRESS+"/dzis/edit", {
          method: "POST",
          body: formData,
        });
    
        if (!response.ok) {
          throw new Error("Failed to edit dzi");
        }
    
        const data = await response.json();
        if (data) {
          setNewEditName(rowVal + '_' + colVal)
          fetchCampaigns();
        } else {
          throw new Error("DZI folder path not found in response");
        }
      } catch (error) {
        alert("Failed to edit dzi. Please try again.");
      } finally {
        handleAddEditDziModalClose();
      }
    }
  }

  const handleDziExport = async () => {
    setExportImportOn(true);
    const params = new URLSearchParams({ campaign_name: selectedCampaign.name, dzi_name: selectedDzi.name });
    try {
      const response = await fetch(`${API_ADDRESS}/dzis/export?${params.toString()}`, {
        method: "POST",
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(errorText || "Failed to export dzi");
      }

      // ✅ Convert response to Blob (binary data)
      const blob = await response.blob();

      // ✅ Create a download link for the ZIP
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `${selectedDzi.name}.zip`; // default download name
      document.body.appendChild(a);
      a.click();

      // ✅ Cleanup
      a.remove();
      window.URL.revokeObjectURL(url);

    } catch (error) {
      alert(error.message);
    } finally {
      fetchCampaigns();
      setExportImportOn(false);
    }
  }
  
  const handleSelectZip = () => {
    fileInputRef.current.click();
  };

  const handleFileChange = async (e) => {
    const file = e.target.files[0];
    if (!file) return;
    setExportImportOn(true);

    const formData = new FormData();
    formData.append("campaign_name", selectedCampaign.name);
    formData.append("file", file);

    try {
      const response = await fetch(`${API_ADDRESS}/dzis/import`, {
        method: "POST",
        body: formData,
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(errorText || "Failed to upload ZIP");
      }
  
      fetchCampaigns();

    } catch (err) {
      alert("Upload failed: " + err.message);
    } finally {
      setExportImportOn(false);
      e.target.value = "";
    }
  };

  const handleDownloadCsv = async (csvName) => {
    const params = new URLSearchParams({
      campaign_name: selectedCampaign.name,
      dzi_name: selectedDzi.name,
      csv_name: csvName,
    });

    try {
      const response = await fetch(`${API_ADDRESS}/dzis/exportCsv?${params.toString()}`);

      if (!response.ok) {
        throw new Error("Failed to download CSV");
      }

      // Get file blob and trigger download
      const blob = await response.blob();
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = csvName; // downloaded file name
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.URL.revokeObjectURL(url);
    } catch (error) {
      console.error("Download failed:", error);
      alert("Failed to download CSV");
    }
  };
const handleLaunchScanner = () => {
    setScannerMode("campaign");
    setScannerOpen(true);
};

const handleCloseScanner = async () => {
    setScannerOpen(false);
    setSelectedDzi(null);

    await fetchCampaigns();
};

  return (
    <Box>
      {/* Header with back button */}
      <AppBar position="static" color="primary">
        <Toolbar>
          <IconButton edge="start" color="inherit" onClick={() => {
              setSelectedDzi(null);
              setScreenAddress(HOME_ADDRESS);
            }}>
            <ArrowBackIcon />
          </IconButton>
          <Typography variant="h5" sx={{ color: "white", fontWeight: "bold", ml: 1 }}>
            {selectedCampaign.name}
          </Typography>
        </Toolbar>
      </AppBar>

      {/* DZIs Heading */}
      <Box sx={{ mt: 4, px: 3 }}>
        <Typography variant="h6" gutterBottom>
          DZIs
        </Typography>

        {/* Buttons */}
        <Box sx={{ display: "flex", gap: 2, mb: 3 }}>
          <Button
            variant="contained"
            color="primary"
            disabled={selectedDzi}
            onClick={() => {
              handleAddEditDziModalOpen(false)
            }}
          >
            Add New DZI
          </Button>
          <Button
            variant="contained"
            color="secondary"
            disabled={!selectedDzi}
            onClick={() => {
              handleAddEditDziModalOpen(true)
            }}
          >
            Edit DZI
          </Button>
          <Button
            variant="contained"
            color="error"
            disabled={!selectedDzi}
						onClick={handleDeleteDzi}
          >
            Delete DZI
          </Button>
          <input
            type="file"
            accept=".zip"
            ref={fileInputRef}
            style={{ display: "none" }}
            onChange={handleFileChange}
          />
          <Button 
            variant="contained"
            color="info"
            disabled={selectedDzi}
            onClick={handleSelectZip}
          >
            Import DZI
          </Button>
          <Button
            variant="contained"
            color="success"
            disabled={!selectedDzi}
            onClick={() => {
              handleDziExport()
            }}
          >
            Export DZI
          </Button>
          <Button
            variant="contained"
            color="success"
            disabled={!selectedDzi}
						onClick={() => {
              setSingleDziMode(true);
							setScreenAddress(VIEWER_ADDRESS);
						}}
          >
            View DZI
          </Button>
          <Button
    variant="contained"
    color="warning"
    onClick={handleLaunchScanner}
>
    Launch Scanner
</Button>
        </Box>

        {/* DZIs Table */}
        <TableContainer component={Paper}>
          <Table>
            <TableHead>
              <TableRow>
                <TableCell sx={{ width: 100 }}>Select</TableCell>
                <TableCell sx={{ width: 80 }}>S.No.</TableCell>
                <TableCell>Name</TableCell>
                <TableCell>CSV Info</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {dzis && dzis.map((dzi, index) => (
                <TableRow key={index}>
                  <TableCell>
                    <Switch
                      checked={selectedDzi !== null && selectedDzi.name === dzi.name}
                      onChange={() => handleSelect(dzi)}
                    />
                  </TableCell>
                  <TableCell>{index + 1}</TableCell>
                  <TableCell>{dzi.name}</TableCell>
                  <TableCell>
                    <Link
                      component="button"
                      onClick={handleCsvInfoModalOpen}
                      underline="hover"
                      disabled={!(selectedDzi !== null && selectedDzi.name === dzi.name)}
                    >
                      Show Info
                    </Link>
                  </TableCell>
                  <TableCell></TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      </Box>

      {/* Add/Edit Campaign Modal */}
      <Modal open={addEditDziModal} onClose={handleAddEditDziModalClose}>
        <Box
          sx={{
            position: "absolute",
            top: "50%",
            left: "50%",
            transform: "translate(-50%, -50%)",
            width: 400,
            bgcolor: "background.paper",
            borderRadius: 2,
            boxShadow: 24,
            p: 4,
            display: "flex",
            flexDirection: "column",
            gap: 2
          }}
        >
          <Typography variant="h6" component="h2">
            {editDziMode ? "Edit" : "Create"} DZI
          </Typography>

          {/* Toggle between Normal & Custom mode */}
          <FormControlLabel
            control={
              <Switch
                checked={customMode}
                onChange={(e) => {
                  setCustomMode(e.target.checked);
                  if (!e.target.checked) {
                    // custom → normal (floor values)
                    setRowVal(Math.floor(parseFloat(rowVal)) || 0);
                    setColVal(ColNumberToString(Math.floor(ColStringToNumber(colVal)) || 0));
                  }
                }}
              />
            }
            label="Custom Mode"
          />

          {/* Normal Mode: Dropdowns */}
          {!customMode && (
            <Box sx={{ display: "flex", gap: 2 }}>
              {/* Row (with +/- buttons) */}
              <Box
                sx={{ display: "flex", flexDirection: "column", alignItems: "center", flex: 1 }}
              >
                <IconButton onClick={() => increment(true, setRowVal, rowVal, 999)} size="small">
                  <AddIcon />
                </IconButton>
                <FormControl fullWidth>
                  <Select value={rowVal} onChange={(e) => {
                      const val = e.target.value
                      setRowVal(val)
                      if (!editDziMode) {
                        setDziName(val + "_" + colVal);
                      }
                  }}>
                    {Array.from({ length: 1000 }, (_, i) => (
                      <MenuItem key={i} value={i}>
                        {i}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
                <IconButton onClick={() => decrement(true, setRowVal, rowVal)} size="small">
                  <RemoveIcon />
                </IconButton>
              </Box>

              {/* Column (with +/- buttons) */}
              <Box
                sx={{ display: "flex", flexDirection: "column", alignItems: "center", flex: 1 }}
              >
                <IconButton
                  onClick={() => increment(false, setColVal, ColStringToNumber(colVal), 26 * 27 - 1)}
                  size="small"
                >
                  <AddIcon />
                </IconButton>
                <FormControl fullWidth>
                  <Select value={colVal} onChange={(e) => {
                      const val = e.target.value
                      setColVal(val)
                      if (!editDziMode) {
                        setDziName(rowVal + "_" + val);
                      }
                  }}>
                    {Array.from({ length: 26 * 27 }, (_, i) => (
                      <MenuItem key={i} value={ColNumberToString(i)}>
                        {ColNumberToString(i)}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
                <IconButton onClick={() => decrement(false, setColVal, ColStringToNumber(colVal))} size="small">
                  <RemoveIcon />
                </IconButton>
              </Box>
            </Box>
          )}

          {/* Custom Mode: Text Inputs with regex */}
          {customMode && (
            <Box sx={{ display: "flex", gap: 2 }}>
              {/* Row Input */}
              <TextField
                fullWidth
                label="Row (0.0 - 999.9)"
                value={rowVal}
                onChange={(e) => {
                  const val = e.target.value;
                  // Allow: empty, integer (0–999), integer + ".", or integer + ".digit"
                  const regex = /^(?:[0-9]{1,3})(?:\.[0-9]?)?$/;
                  if (val === "" || regex.test(val)) {
                    setRowVal(val);
                    if (!editDziMode) {
                      setDziName(val + "_" + colVal);
                    }
                  }
                }}
              />

              {/* Column Input */}
              <TextField
                fullWidth
                label="Column (A - ZZ or A.0 - ZZ.9)"
                value={colVal} // colVal is a string in UI
                onChange={(e) => {
                  const val = e.target.value.toUpperCase();
                  // allow empty while typing OR valid final/intermediate forms:
                  // "A", "A.", "A.3", "AA", "AA.", "AA.9"
                  const regex = /^([A-Z]{1,2})(?:\.[0-9]?)?$/;
                  if (val === "" || regex.test(val)) {
                    setColVal(val);
                    if (!editDziMode) {
                      setDziName(rowVal + "_" + val);
                    }
                  }
                }}
                helperText="Letters (1-2) optionally + .digit (0-9)"
              />
            </Box>
          )}

          <Box sx={{ display: "flex", gap: 2 }}>
            {/* Row Input */}
            <TextField
              fullWidth
              label="Name"
              value={dziName}
              onChange={(e) => {
                const val = e.target.value;
                setDziName(val);
              }}
            />
          </Box>

          <Button variant="contained" color="primary" onClick={handleAddEditDzi}>
            Submit
          </Button>
        </Box>
      </Modal>

      {/* CSV Info Modal */}
      <Modal open={csvInfoModal} onClose={handleCsvInfoModalClose}>
        <Box
          sx={{
            position: "absolute",
            top: "50%",
            left: "50%",
            transform: "translate(-50%, -50%)",
            width: 400,
            bgcolor: "background.paper",
            borderRadius: 2,
            boxShadow: 24,
            p: 4,
            display: "flex",
            flexDirection: "column",
            gap: 2
          }}
        >
          <Typography variant="h6" component="h2">
            DZI Info
          </Typography>
          <Box
            sx={{
              display: "grid",
              gridTemplateColumns: "1fr 1fr",
              gap: 1,
              mt: 1,
            }}
          >
            {selectedDzi?.dzi_info?.dzi_meta_data !== 2 && 
              <Typography variant="subtitle2" sx={{ fontWeight: "bold" }}>
                {selectedDzi?.dzi_info?.dzi_meta_data === 1 ? "Full Structure Length" : "CSV"}
              </Typography>
            }
            <Typography variant="subtitle2" sx={{ fontWeight: "bold" }}>
              {selectedDzi?.dzi_info?.dzi_meta_data === 2 ? "Number of Frames Skipped" : "Frame Length"}
            </Typography>

            {selectedDzi?.dzi_info?.frame_lengths?.map((frameLength, index) => (
              <React.Fragment key={index}>
                {selectedDzi?.dzi_info?.dzi_meta_data !== 2 &&
                  <>
                    {selectedDzi?.dzi_info?.dzi_meta_data === 1 ?
                      selectedDzi?.dzi_info?.full_structure_lengths?.length > index ? <Typography>{selectedDzi?.dzi_info?.full_structure_lengths[index]}</Typography> : <></> :
                      selectedDzi?.dzi_info?.csv_names?.length > index ?
                      <Typography
                        sx={{
                          color: "#1976d2",
                          textDecoration: "underline",
                          cursor: "pointer",
                          "&:hover": { color: "#0d47a1" },
                        }}
                        onClick={() => handleDownloadCsv(selectedDzi?.dzi_info?.csv_names[index])}>
                          {selectedDzi?.dzi_info?.csv_names[index]}
                      </Typography> : <></>
                    }
                  </>
                }
                <Typography>{frameLength}</Typography>
              </React.Fragment>
            ))}
          </Box>
        </Box>
      </Modal>

      {/* Export/Import Loader*/}
      <Dialog
        open={exportImportOn}
        PaperProps={{
          sx: {
            padding: 4,
            borderRadius: 3,
            textAlign: "center",
            display: "flex",
            flexDirection: "column",
            alignItems: "center",
            gap: 2,
          },
        }}
      >
        <CircularProgress size={50} />
        <Typography variant="h6" sx={{ mt: 2 }}>
          Exporting Dzi...
        </Typography>
        <Typography variant="body2" sx={{ color: "gray" }}>
          Please wait while your ZIP is being prepared.
        </Typography>
      </Dialog>


{/* Direct Scanner */}
<Dialog
    open={scannerOpen}
    fullScreen
    onClose={handleCloseScanner}
>
    <BridgePylonScanner
        scannerMode="campaign"
        selectedCampaign={selectedCampaign}
        debugMode={debugMode}
        onClose={handleCloseScanner}
    />
</Dialog>
    </Box>

  );
};

export default Campaign;
