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
  Modal,
  TextField
} from "@mui/material";
import { API_ADDRESS, ADD_NEW_DZI_ADDRESS, CAMPAIGN_ADDRESS, VIEWER_ADDRESS } from "../common";

const Home = ({ setScreenAddress, campaigns, selectedCampaign, setSelectedCampaign, fetchCampaigns, setDebugMode, setSingleDziMode }) => {
  const fileInputRef = useRef(null);
  const [addEditModal, setAddEditModal] = useState(false);
  const [newCampaignName, setNewCampaignName] = useState("");
  const [editCampaignMode, setEditCampaignMode] = useState(false);
  const [exportImportOn, setExportImportOn] = useState(false);

  const handleSelect = (campaign) => {
    setSelectedCampaign(!selectedCampaign ? campaign : selectedCampaign.name === campaign.name ? null : campaign);
  };
  
  const handleAddEditCampaign = async () => {
    const formData = new FormData();
    if (editCampaignMode === true) {
      formData.append(`campaign_name`, selectedCampaign.name);
      formData.append(`new_campaign_name`, newCampaignName);
    } else {
      formData.append(`campaign_name`, newCampaignName);
    }
    try {
      const subAdd = editCampaignMode === true ? "edit" : "create"
      const response = await fetch(API_ADDRESS+"/campaigns/"+subAdd, {
        method: "POST",
        body: formData,
      });
  
      if (!response.ok) {
        const errorMessage = await response.text();
        throw new Error(errorMessage);
      }
  
      const data = await response.json();
      if (data) {
        fetchCampaigns();
      } else {
        throw new Error("Campaign folder path not found in response");
      }
    } catch (error) {
      alert(error);
    } finally {
      handleAddEditModalClose();
    }
  }

  const handleDeleteCampaign = async () => {
    const formData = new FormData();
    formData.append(`campaign_name`, selectedCampaign.name);
    try {
      const response = await fetch(API_ADDRESS+"/campaigns/delete", {
        method: "POST",
        body: formData,
      });
  
      if (!response.ok) {
        throw new Error("Failed to delete campaign");
      }
  
      const data = await response.json();
      if (data) {
        setSelectedCampaign(null);
      } else {
        throw new Error("DZI folder path not found in response");
      }
    } catch (error) {
      alert("Failed to delete dzi. Please try again.");
    } finally {
      fetchCampaigns();
    }
  }

  const handleAddEditModalOpen = (isEdit) => {
    setEditCampaignMode(isEdit)
    if (isEdit === true) {
      setNewCampaignName(selectedCampaign.name)
    }
    setAddEditModal(true);
  }

  const handleAddEditModalClose = () => {
    setNewCampaignName("");
    setAddEditModal(false);
  }

  const handleOnChangeNewCampaignName = (e) => {
    setNewCampaignName(e.target.value.replace(/[\s/\\]/g, ""));
  }

  const handleCampaignExport = async () => {
    setExportImportOn(true);
    const params = new URLSearchParams({ campaign_name: selectedCampaign.name });
    try {
      const response = await fetch(`${API_ADDRESS}/campaigns/export?${params.toString()}`, {
        method: "POST",
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(errorText || "Failed to export campaign");
      }

      // ✅ Convert response to Blob (binary data)
      const blob = await response.blob();

      // ✅ Create a download link for the ZIP
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `${selectedCampaign.name}.zip`; // default download name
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
    formData.append("file", file);

    try {
      const response = await fetch(`${API_ADDRESS}/campaigns/import`, {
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

  return (
    <Box>
      {/* Header */}
      <AppBar position="static" color="primary">
        <Toolbar>
          <Typography variant="h5" sx={{ color: "white", fontWeight: "bold" }}>
            Vid2Canvas
          </Typography>
        </Toolbar>
      </AppBar>

      {/* DZI Campaigns Heading */}
      <Box sx={{ mt: 4, px: 3 }}>
        <Typography id="campaigns-heading" variant="h6" gutterBottom>
          DZI Campaigns
        </Typography>

        {/* Buttons */}
        <Box sx={{ display: "flex", gap: 2, mb: 3 }}>
          <Button
            variant="contained"
            color="primary"
            disabled={selectedCampaign}
            onClick={() => {
              handleAddEditModalOpen(false)
            }}
          >
            Add New Campaign
          </Button>
          <Button
            variant="contained"
            color="secondary"
            disabled={!selectedCampaign}
            onClick={() => {
              handleAddEditModalOpen(true)
            }}
          >
            Edit Campaign
          </Button>
          <Button
            variant="contained"
            color="error"
            disabled={!selectedCampaign}
            onClick={handleDeleteCampaign}
          >
            Delete Campaign
          </Button>
          <Button
            variant="contained"
            color="info"
            disabled={!selectedCampaign}
            onClick={() => {
              setScreenAddress(CAMPAIGN_ADDRESS);
            }}
          >
            List DZIs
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
            onClick={handleSelectZip}
            disabled={selectedCampaign}
          >
            Import Campaign
          </Button>
          <Button
            variant="contained"
            color="info"
            disabled={!selectedCampaign}
            onClick={() => {
              handleCampaignExport()
            }}
          >
            Export Campaign
          </Button>
          <Button
            variant="contained"
            color="info"
            disabled={!selectedCampaign}
            onClick={() => {
              setSingleDziMode(false);
              setScreenAddress(VIEWER_ADDRESS);
            }}
          >
            View DZIs
          </Button>
          <Button
            variant="contained"
            color="info"
            disabled={selectedCampaign}
            onClick={() => {
              setDebugMode(true);
              setScreenAddress(ADD_NEW_DZI_ADDRESS);
            }}
          >
            Debug DZI
          </Button>
        </Box>

        {/* Campaigns Table */}
        <TableContainer component={Paper}>
          <Table aria-labelledby="campaigns-heading">
            <TableHead>
              <TableRow>
                <TableCell sx={{ width: 100 }}>Select</TableCell>
                <TableCell sx={{ width: 80 }}>S.No.</TableCell>
                <TableCell>Name</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {campaigns && campaigns.map((campaign, index) => (
                <TableRow key={index}>
                  <TableCell>
                    <Switch
                      slotProps={{ input: { "aria-label": `Select campaign ${campaign.name}` } }}
                      checked={selectedCampaign !== null && selectedCampaign !== undefined && selectedCampaign.name === campaign.name}
                      onChange={() => handleSelect(campaign)}
                    />
                  </TableCell>
                  <TableCell>{index + 1}</TableCell>
                  <TableCell>{campaign.name}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      </Box>

      {/* Add Campaign Modal */}
      <Modal open={addEditModal} onClose={handleAddEditModalClose}>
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
            {editCampaignMode ? "Edit" : "Create"} DZI
          </Typography>

          <TextField
            fullWidth
            label="Name"
            variant="outlined"
            value={newCampaignName}
            onChange={(e) => handleOnChangeNewCampaignName(e)}
          />

          <Button
            variant="contained"
            color="primary"
            onClick={handleAddEditCampaign}
            disabled={editCampaignMode ? (newCampaignName.trim() === "" || newCampaignName === selectedCampaign.name) : newCampaignName.trim() === ""}
          >
            Submit
          </Button>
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
          Exporting Campaign...
        </Typography>
        <Typography variant="body2" sx={{ color: "gray" }}>
          Please wait while your ZIP is being prepared.
        </Typography>
      </Dialog>
    </Box>
  );
};

export default Home;
