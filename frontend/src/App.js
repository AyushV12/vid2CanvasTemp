import React, { useEffect, useState } from "react";
import Add from "./components/Add";
import Annotation from "./components/Annotation";
import Home from "./components/Home";
import Campaign from "./components/Campaign";
import { API_ADDRESS, ADD_NEW_DZI_ADDRESS, CAMPAIGN_ADDRESS, HOME_ADDRESS, VIEWER_ADDRESS } from "./common";

const App = () => {
  
  // NEW UI
  const [newUI, setNewUI] = useState(true);
  const [screenAddress, setScreenAddress] = useState(HOME_ADDRESS);
  const [selectedCampaign, setSelectedCampaign] = useState(null);
  const [selectedCampaignName, setSelectedCampaignName] = useState("");
  const [selectedDzi, setSelectedDzi] = useState(null);
  const [tileSources, setTileSources] = useState(null);
  const [campaigns, setCampaigns] = useState([]);
  const [newAddedDzi, setNewAddedDzi] = useState(null);
  const [dziRowVal, setDziRowVal] = useState(0);
  const [dziColVal, setDziColVal] = useState(0);
  const [dziName, setDziName] = useState("");
  const [refresher, setRefresher] = useState(false);
  const [debugMode, setDebugMode] = useState(false);
  const [singleDziMode, setSingleDziMode] = useState(false);

  useEffect(() => {
    console.log('Fetching Campaigns...')
    const extractCSV = async () => {
      console.log('checkTools started')
      try {
        const res = await fetch(API_ADDRESS + "/check-extractCSV");
        const data = await res.json();
        console.log("Check csvExtract result:", data);
      } catch (err) {
        console.error("Failed to check csvExtract:", err);
      }
    };
  
    extractCSV();
    fetchCampaigns();
  }, [])

  useEffect(() => {
    let prevSelectedCampaignName = ""
    if (selectedCampaign) {
      prevSelectedCampaignName = selectedCampaign.name;
      setSelectedCampaign(null);
      setSelectedCampaign(campaigns.find((item) => item.name === selectedCampaign.name))
    }
  }, [campaigns])

  useEffect(() => {
    if (selectedCampaign === null) {
      setTileSources(null);
    } else {
      if (selectedDzi === null) {
        setSingleDziMode(false);
        setTileSources(selectedCampaign.dzis);
      } else {
        setTileSources([selectedDzi]);
        setSingleDziMode(true);
        if (newAddedDzi !== null) {
          setNewAddedDzi(null);
          setScreenAddress(VIEWER_ADDRESS);
        }
      }
    }
  }, [selectedDzi]);

  useEffect(() => {
    if (selectedCampaign === null || selectedCampaign === undefined) {
      setTileSources(null);
      setSelectedCampaignName("");
    } else {
      if (newAddedDzi !== null) {
        setSelectedDzi(selectedCampaign.dzis.find((item) => item.name === newAddedDzi.folder_name))
      } else {
        if (selectedDzi === null || selectedDzi === undefined) {
          setTileSources(selectedCampaign.dzis);
        } else {
          setTileSources([selectedDzi]);
        }
      }
      setSelectedCampaignName(selectedCampaign.name);
    }
  }, [selectedCampaign]);

  useEffect(() => {
    if (newAddedDzi !== null) {
      if (debugMode === false) {
        setSelectedCampaign(campaigns.find((item) => item.name === selectedCampaign.name))
      }
    }
    if (selectedCampaign !== null && selectedCampaign === undefined) {
      setSelectedCampaign(campaigns.find((item) => item.name === selectedCampaign.name))
      setSelectedDzi(null);
    }
  }, [campaigns])

  useEffect(() => {
    if (newAddedDzi !== null) {
      setSingleDziMode(true);
      if (debugMode === false) {
        fetchCampaigns();
      } else {
        console.log("New Added DZI: ", newAddedDzi);
        setSelectedCampaignName(newAddedDzi.folder_name);
        setTileSources([{
          "name": newAddedDzi.folder_name,
          "dzi_info": newAddedDzi,
        }]);
        setScreenAddress(VIEWER_ADDRESS);
        setNewAddedDzi(null);
      }
    }
  }, [newAddedDzi])

  const handleAddDzi = async (data) => {
    console.log(data,"handle DZI")
    try {
      await fetchCampaigns();
      setNewAddedDzi(data)
    } catch (err) {
      console.error("Failed to fetch campaigns: ", err);
    }
  }
  
  const fetchCampaigns = async () => {
    try {
      const res = await fetch(API_ADDRESS + "/campaigns/getAll");
      const data = await res.json();
      setCampaigns(data)
    } catch (err) {
      console.error("Failed to fetch campaigns: ", err);
    } finally {
      setRefresher(!refresher);
    }
  };

  return (
    <div className="min-h-screen bg-gray-100 flex flex-col items-center justify-center p-4">
      {newUI ? 
        <>
          {
            screenAddress === HOME_ADDRESS &&
            <Home
              setScreenAddress={setScreenAddress}
              campaigns={campaigns}
              selectedCampaign={selectedCampaign}
              setSelectedCampaign={setSelectedCampaign}
              fetchCampaigns={fetchCampaigns}
              setDebugMode={setDebugMode}
              setSingleDziMode={setSingleDziMode}
            />
          }
          {
            screenAddress === CAMPAIGN_ADDRESS &&
            <Campaign
              refresher={refresher}
              setScreenAddress={setScreenAddress}
              selectedCampaign={selectedCampaign}
              selectedDzi={selectedDzi}
              setSelectedDzi={setSelectedDzi}
              fetchCampaigns={fetchCampaigns}
              rowVal={dziRowVal}
              setRowVal={setDziRowVal}
              colVal={dziColVal}
              setColVal={setDziColVal}
              dziName={dziName}
              setDziName={setDziName}
              setSingleDziMode={setSingleDziMode}
              debugMode={debugMode}
            />
          }
          {
            screenAddress === ADD_NEW_DZI_ADDRESS &&
            <Add
              setScreenAddress={setScreenAddress}
              selectedCampaign={selectedCampaign}
              handleAddDzi={handleAddDzi}
              rowVal={dziRowVal}
              colVal={dziColVal}
              dziName={dziName}
              debugMode={debugMode}
              setDebugMode={setDebugMode}
              setSingleDziMode={setSingleDziMode}
            />
          }
          {
            screenAddress === VIEWER_ADDRESS &&
            <Annotation
              setScreenAddress={setScreenAddress}
              selectedCampaignName={selectedCampaignName}
              tileSources={tileSources}
              debugMode={debugMode}
              setDebugMode={setDebugMode}
              singleDziMode={singleDziMode}
            />
          }
        </>
      : <>
      </>}
    </div>
  );
};

export default App;