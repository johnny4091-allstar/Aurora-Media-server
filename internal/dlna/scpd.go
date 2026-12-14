package dlna

const scpdHead = `<?xml version="1.0"?><scpd xmlns="urn:schemas-upnp-org:service-1-0"><specVersion><major>1</major><minor>0</minor></specVersion>`

func arg(name, dir, v string) string {
	return `<argument><name>` + name + `</name><direction>` + dir + `</direction><relatedStateVariable>` + v + `</relatedStateVariable></argument>`
}
func sv(ev, name, typ string) string {
	return `<stateVariable sendEvents="` + ev + `"><name>` + name + `</name><dataType>` + typ + `</dataType></stateVariable>`
}

var cdsSCPD = scpdHead + `<actionList>` +
	`<action><name>GetSearchCapabilities</name><argumentList>` + arg("SearchCaps", "out", "SearchCapabilities") + `</argumentList></action>` +
	`<action><name>GetSortCapabilities</name><argumentList>` + arg("SortCaps", "out", "SortCapabilities") + `</argumentList></action>` +
	`<action><name>GetSystemUpdateID</name><argumentList>` + arg("Id", "out", "SystemUpdateID") + `</argumentList></action>` +
	`<action><name>Browse</name><argumentList>` + arg("ObjectID", "in", "A_ARG_TYPE_ObjectID") + arg("BrowseFlag", "in", "A_ARG_TYPE_BrowseFlag") + arg("Filter", "in", "A_ARG_TYPE_Filter") +
	arg("StartingIndex", "in", "A_ARG_TYPE_Index") + arg("RequestedCount", "in", "A_ARG_TYPE_Count") + arg("SortCriteria", "in", "A_ARG_TYPE_SortCriteria") +
	arg("Result", "out", "A_ARG_TYPE_Result") + arg("NumberReturned", "out", "A_ARG_TYPE_Count") + arg("TotalMatches", "out", "A_ARG_TYPE_Count") + arg("UpdateID", "out", "A_ARG_TYPE_UpdateID") + `</argumentList></action>` +
	`</actionList><serviceStateTable>` +
	sv("no", "A_ARG_TYPE_ObjectID", "string") + sv("no", "A_ARG_TYPE_Result", "string") + sv("no", "A_ARG_TYPE_BrowseFlag", "string") + sv("no", "A_ARG_TYPE_Filter", "string") +
	sv("no", "A_ARG_TYPE_SortCriteria", "string") + sv("no", "A_ARG_TYPE_Index", "ui4") + sv("no", "A_ARG_TYPE_Count", "ui4") + sv("no", "A_ARG_TYPE_UpdateID", "ui4") +
	sv("no", "SearchCapabilities", "string") + sv("no", "SortCapabilities", "string") + sv("yes", "SystemUpdateID", "ui4") + `</serviceStateTable></scpd>`

var cmSCPD = scpdHead + `<actionList>` +
	`<action><name>GetProtocolInfo</name><argumentList>` + arg("Source", "out", "SourceProtocolInfo") + arg("Sink", "out", "SinkProtocolInfo") + `</argumentList></action>` +
	`<action><name>GetCurrentConnectionIDs</name><argumentList>` + arg("ConnectionIDs", "out", "CurrentConnectionIDs") + `</argumentList></action>` +
	`<action><name>GetCurrentConnectionInfo</name><argumentList>` + arg("ConnectionID", "in", "A_ARG_TYPE_ConnectionID") + arg("RcsID", "out", "A_ARG_TYPE_RcsID") +
	arg("AVTransportID", "out", "A_ARG_TYPE_AVTransportID") + arg("ProtocolInfo", "out", "A_ARG_TYPE_ProtocolInfo") + arg("PeerConnectionManager", "out", "A_ARG_TYPE_ConnectionManager") +
	arg("PeerConnectionID", "out", "A_ARG_TYPE_ConnectionID") + arg("Direction", "out", "A_ARG_TYPE_Direction") + arg("Status", "out", "A_ARG_TYPE_ConnectionStatus") + `</argumentList></action>` +
	`</actionList><serviceStateTable>` +
	sv("yes", "SourceProtocolInfo", "string") + sv("yes", "SinkProtocolInfo", "string") + sv("yes", "CurrentConnectionIDs", "string") +
	sv("no", "A_ARG_TYPE_ConnectionStatus", "string") + sv("no", "A_ARG_TYPE_ConnectionManager", "string") + sv("no", "A_ARG_TYPE_Direction", "string") +
	sv("no", "A_ARG_TYPE_ProtocolInfo", "string") + sv("no", "A_ARG_TYPE_ConnectionID", "i4") + sv("no", "A_ARG_TYPE_AVTransportID", "i4") + sv("no", "A_ARG_TYPE_RcsID", "i4") + `</serviceStateTable></scpd>`
