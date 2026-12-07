# Systems


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**registrationCompletionDate** | **number** | [Read-Only] Date the system was registered into eMASS. | [optional] [default to undefined]
**systemLifeCycleAcquisitionPhase** | **string** | [Read-Only] Identifies the current System Acquisition Phase for programs of record. | [optional] [default to undefined]
**specialType** | **string** | [Read-Only] Lists applicable tracking indicator(s). | [optional] [default to undefined]
**specialTypeDescription** | **string** | [Read-Only] Provides a brief reason for any tracking indicator(s) selected. | [optional] [default to undefined]
**missionPortfolio** | **string** | [Read-Only] Identifies the appropriate portfolio or capability area. Navy only. | [optional] [default to undefined]
**isNNPI** | **boolean** | [Read-Only] Indicates whether Naval Nuclear Propulsion Information (NNPI) is stored, disseminated, or processed through this system. Navy only. | [optional] [default to undefined]
**isRBC** | **boolean** | [Read-Only] Indicates whether the system is pursuing an RBC authorization. Navy only. | [optional] [default to undefined]
**isWaiver** | **boolean** | [Read-Only] Indicates if the system has a waiver from OPNAV N2N6G (DDCIO(N)) to proceed with a DIACAP accreditation. Navy and DIACAP only. | [optional] [default to undefined]
**programOffice** | **string** | [Read-Only] The system record\&#39;s Program Office. Navy only. | [optional] [default to undefined]
**vramId** | **string** | [Read-Only] Vulnerability Remediation Asset Manager (VRAM) identification number. \&quot;N/A\&quot; indicates the system record is not currently registered in VRAM.  Navy only. | [optional] [default to undefined]
**systemId** | **number** | [Read-only] Unique system record identifier. | [optional] [default to undefined]
**policy** | **string** | [Read-only] RMF/DIACAP Policy identifier for the system record. | [optional] [default to undefined]
**registrationType** | **string** | [Read-Only] Registration type of the system record. Values include (assessAndAuthorize, assessOnly, guest, regular, functional, cloudServiceProvider.) | [optional] [default to undefined]
**name** | **string** | [Read-only] Name of the system record. | [optional] [default to undefined]
**acronym** | **string** | [Read-only] Acronym of the system record. | [optional] [default to undefined]
**description** | **string** | [Read-only] Description of the system record. | [optional] [default to undefined]
**instance** | **string** | [Read-Only] Name of the top-level component that owns the system. | [optional] [default to undefined]
**owningOrganization** | **string** | [Read-Only] Owning organization of the system record. Values match the eMASS instance Organizational Hierarchy. | [optional] [default to undefined]
**secondaryOrganization** | **string** | [Read-only] Secondary organization that owns the system record (i.e. Sub-Organization-level. | [optional] [default to undefined]
**versionReleaseNo** | **string** | [Read-only] Version/Release Number of system record. | [optional] [default to undefined]
**systemType** | **string** | [Read-only] Type of the system record. RMF values include the following options (IS Major Application, IS Enclave, Platform IT System). DIACAP values include the following options (Platform IT Interconnection, AIS Application, Outsourced IT-Based Process (DoD-controlled), Enclave, Outsourced IT-Based Process (service provider shared)) | [optional] [default to undefined]
**isNSS** | **boolean** | [Read-only] Is the system record a National Security System? | [optional] [default to undefined]
**isPublicFacing** | **boolean** | [Read-only] Does the system record have a public facing component/presence. | [optional] [default to undefined]
**coamsId** | **number** | [Read-only] Corresponding Cyber Operational Attributes Management System (COAMS) identifier for the system record. | [optional] [default to undefined]
**isTypeAuthorization** | **boolean** | [Read-only] Identifies if system is a Type Authorization. | [optional] [default to undefined]
**ditprId** | **string** | [Read-only] DITPR ID of the system record. | [optional] [default to undefined]
**apmsId** | **string** | [Read-Only] Same field as ditprId but displays as apmsId for Army only. | [optional] [default to undefined]
**vasiId** | **string** | [Read-Only] Same field as ditprId but displays as vasiId for VA only. | [optional] [default to undefined]
**authorizationStatus** | **string** | [Read-only] Authorization Status of the system record. | [optional] [default to undefined]
**authorizationDate** | **number** | [Read-only] Authorization Date of the system record. | [optional] [default to undefined]
**authorizationTerminationDate** | **number** | [Read-only] Authorization Termination Date of the system record. | [optional] [default to undefined]
**authorizationLength** | **number** | [Read-only] Length of system\&#39;s Authorization. Calculated based off of Authorization Date &amp; Authorization Termination Date. | [optional] [default to undefined]
**securityControlsAssessorExecutiveSummary** | **string** | [Read-Only] Document an assessment of overall cybersecurity risk (Very Low, Low, Moderate, High, Very High) and identify the key drivers for assessment. | [optional] [default to undefined]
**riskReviewExecutiveSummary** | **string** | [Read-Only] Document an assessment of overall cybersecurity risk (Very Low, Low, Moderate, High, Very High) and identify the key drivers for assessment. VA only | [optional] [default to undefined]
**termsForAuth** | **string** | [Read-only] Terms/Conditions for receiving and maintaining the system\&#39;s Authorization. Assigned by the Authorizing Official. | [optional] [default to undefined]
**securityPlanApprovalStatus** | **string** | [Read-only] Status of the approval of the system\&#39;s RMF Security Plan. Values include the following options (Approved, Denied, Not Yet Approved). | [optional] [default to undefined]
**securityPlanApprovalDate** | **number** | [Read-only] Approval date of the system\&#39;s RMF Security Plan. | [optional] [default to undefined]
**missionCriticality** | **string** | [Read-only] Mission Criticality of the system record. | [optional] [default to undefined]
**geographicalAssociation** | **string** | [Read-only] Geographical Association of the system record. | [optional] [default to undefined]
**systemOwnershipControlled** | **string** | [Read-only] Ownership of the system record. | [optional] [default to undefined]
**governingMissionArea** | **string** | [Read-only] Governing Mission Area of the system record. | [optional] [default to undefined]
**primaryFunctionalArea** | **string** | [Read-only] Primary functional area of the system record. | [optional] [default to undefined]
**secondaryFunctionalArea** | **string** | [Read-only] Secondary functional area of the system record. | [optional] [default to undefined]
**primaryControlSet** | **string** | [Read-only] Primary Control Set of the system record. RMF values include the following options (NIST SP 800-53 Revision 4), DIACAP values include the following options (DoDI 8500.2) | [optional] [default to undefined]
**confidentiality** | **string** | [Read-only] Confidentiality of the system record. RMF values include the following options (High, Moderate, Low) | [optional] [default to undefined]
**integrity** | **string** | [Read-only] Integrity of the system record. RMF values include the following options (High, Moderate, Low) | [optional] [default to undefined]
**availability** | **string** | [Read-only] Availability of the system record. RMF values include the following options (High, Moderate, Low) | [optional] [default to undefined]
**appliedOverlays** | **string** | [Read-only] Overlays applied to the system record. Multiple values are separated by semi-colon \&#39;;\&#39;. | [optional] [default to undefined]
**appliedStigs** | **string** | [Read-only] The STIG\&#39;s applied to the system record. | [optional] [default to undefined]
**rmfActivity** | **string** | [Read-only] RMF Activity of the system record. | [optional] [default to undefined]
**crossDomainTicket** | **string** | [Read-only] Cross Domain Tickets of the system record. | [optional] [default to undefined]
**ditprDonId** | **string** | [Read-Only] DITPR-DON identifier of the system record. | [optional] [default to undefined]
**mac** | **string** | [Read-Only] MAC level of the system record. | [optional] [default to undefined]
**dodConfidentiality** | **string** | [Read-Only] DoD Confidentiality level of the system record. | [optional] [default to undefined]
**contingencyPlanRequired** | **boolean** | [Read-Only] Is there a Contingency Plan in place for this system that addresses disruptions in operations? | [optional] [default to undefined]
**contingencyPlanArtifact** | **string** | [Read-Only] Filename of the system\&#39;s Contingency Plan artifact. | [optional] [default to undefined]
**contingencyPlanTested** | **boolean** | [Read-only] Has the system record\&#39;s Contingency Plan been tested? | [optional] [default to undefined]
**contingencyPlanTestDate** | **number** | [Read-only] Date the system record\&#39;s Contingency Plan was tested. | [optional] [default to undefined]
**securityReviewRequired** | **boolean** | [Read-Only] Is the system required to complete a Security Review? | [optional] [default to undefined]
**securityReviewCompleted** | **boolean** | [Read-Only] Has a Security Review been completed for this system? | [optional] [default to undefined]
**securityReviewCompletionDate** | **number** | [Read-Only] Date of the system\&#39;s latest security review or annual assessment. | [optional] [default to undefined]
**nextSecurityReviewDueDate** | **number** | [Read-Only] Date when the system\&#39;s next security review or annual assessment is due by. | [optional] [default to undefined]
**hasOpenPoamItem** | **boolean** | [Read-Only] Does the system record have an Ongoing or Risk Accepted POA&amp;M Item? | [optional] [default to undefined]
**hasOpenPoamItem90to120PastScheduledCompletionDate** | **boolean** | [Read-Only] Does the system record have an Ongoing or Risk Accepted POA&amp;M Item 90 to 120 days past its Scheduled Completion Date? | [optional] [default to undefined]
**hasOpenPoamItem120PlusPastScheudledCompletionDate** | **boolean** | [Read-Only] Does the system record have an Ongoing or Risk Accepted POA&amp;M Item 120 days past its Scheduled Completion Date? | [optional] [default to undefined]
**impact** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**hasCUI** | **boolean** | [Read-only] Does the system record contain and/or process Controlled Unclassified information? | [optional] [default to undefined]
**hasPII** | **boolean** | [Read-only] Does the system record contain and/or process Personally Identifiable Information? | [optional] [default to undefined]
**hasPHI** | **boolean** | [Read-only] Does the system record contain and/or process Personal Health Information? | [optional] [default to undefined]
**ppsmRegistrationRequired** | **string** | [Read-Only] Determine if a PPSM registration is required. | [optional] [default to undefined]
**ppsmRegistryNumber** | **string** | [Read-only] Unique identifier for the DoD\&#39;s Ports, Protocols, and Services Management Registry system. | [optional] [default to undefined]
**ppsmRegistrationExemptionJustification** | **string** | [Read-Only] Clarify why a PPSM registraiton is not necessary. | [optional] [default to undefined]
**interconnectedInformationSystemAndIdentifiers** | **string** | [Read-only] Identify the interconnected information systems and corresponding identifiers within control CA-3. | [optional] [default to undefined]
**privacyImpactAssessmentRequired** | **boolean** | [Read-only] Does the system require a Privacy Impact Assessment? | [optional] [default to undefined]
**privacyImpactAssessmentStatus** | **string** | [Read-only] Status of the PIA, availability values include the following options (Not Started, In Progress, Completed) | [optional] [default to undefined]
**privacyImpactAssessmentDate** | **number** | [Read-only] Date in which the system\&#39;s PIA took place. | [optional] [default to undefined]
**privacyImpactAssessmentArtifact** | **string** | [Read-Only] Filename of the system\&#39;s PIA artifact. | [optional] [default to undefined]
**userDefinedField1** | **string** | [Read-only] User-defined field to augment Ad Hoc Reporting. | [optional] [default to undefined]
**userDefinedField2** | **string** | [Read-only] User-defined field to augment Ad Hoc Reporting. | [optional] [default to undefined]
**userDefinedField3** | **string** | [Read-only] User-defined field to augment Ad Hoc Reporting. | [optional] [default to undefined]
**userDefinedField4** | **string** | [Read-only] User-defined field to augment Ad Hoc Reporting. | [optional] [default to undefined]
**userDefinedField5** | **string** | [Read-only] User-defined field to augment Ad Hoc Reporting. | [optional] [default to undefined]
**currentRmfLifecycleStep** | **string** | [Read-only] Displays the system\&#39;s current step within the RMF Lifecycle. | [optional] [default to undefined]
**otherInformation** | **string** | [Read-only] Include any additional information required by the organization. | [optional] [default to undefined]
**reportsForScorecard** | **boolean** | [Read-only] Indicates if the system reports to the DoD Cyber Hygiene Scorecard. | [optional] [default to undefined]
**highestSystemDataClassification** | **string** | [Read-Only] The overall classification level of information that the System is approved to collect, process, store, and/or distribute. | [optional] [default to undefined]
**overallClassification** | **string** | [Read-Only] Same field as highestSystemDataClassification, but displays as overallClassification for NISP only. | [optional] [default to undefined]
**isHVA** | **boolean** | [Read-Only] Indicates if the system contains High Value Assets. Does not display if value is null | [optional] [default to undefined]
**isFinancialManagement** | **boolean** | [Read-Only] Per OMB Circular A-127, a financial management system includes the core financial systems and the financial portions of mixed systems necessary to support financial management, including automated and manual processes, procedures, and controls, data, hardware, software, and support personnel dedicated to the operation and maintenance of system functions. The following are examples of financial management systems: core financial systems, procurement systems, loan systems, grants systems, payroll systems, budget formulation systems, billing systems, and travel systems.  | [optional] [default to undefined]
**isReciprocity** | **boolean** | [Read-Only] A reciprocity system is any information system that is part of a mutual agreement among participating organizations to accept each other\&#39;s security assessments in order to reuse information system resources and/or to accept each other\&#39;s assessed security posture in order to share information.  | [optional] [default to undefined]
**reciprocityExemption** | **string** | [Read-Only] The following justifications are acceptable for exemption from reciprocity: (a) the existence of the system is classified (not the data, but the existence of the system) or (b) the system\&#39;s authorization to operate is in the process of being pulled (e.g. DATO, Decommission).  | [optional] [default to undefined]
**cloudComputing** | **boolean** | [Read-Only] Is this a cloud-based IS? | [optional] [default to undefined]
**cloudType** | **string** | [Read-Only] Values include the following: (Hybrid, Private, Public) | [optional] [default to undefined]
**authorizationToConnectStatus** | **string** | [Read-Only] The Authority to Connect decision. Values include the following: (Authority to Connect (ATC), Denial of Authority to Connect (DATC), Not Yet Connected, Decommissioned)  | [optional] [default to undefined]
**isSaaS** | **boolean** | [Read-Only] Software as a Service (SaaS) cloud service model. | [optional] [default to undefined]
**isPaaS** | **boolean** | [Read-Only] Platform as a Service (PaaS) cloud service model. | [optional] [default to undefined]
**isIaaS** | **boolean** | [Read-Only] Infrastructure as a Service (IaaS) cloud service model. | [optional] [default to undefined]
**otherServiceModels** | **string** | [Read-Only] Free text field to include other cloud service models. | [optional] [default to undefined]
**needDate** | **number** | [Read-Only] Indicates the date by which the System needs to be deployed to a production environment. | [optional] [default to undefined]
**overallRiskScore** | **string** | [Read-Only] The overall risk score of the system | [optional] [default to undefined]
**isHRR** | **boolean** | [Read-Only] Identifies whether a System has been designated as High Risk Review. USCG and Navy only. | [optional] [default to undefined]
**connectivityAuthorizationDate** | **number** | [Read-Only] The Connectivity Authorization Date. | [optional] [default to undefined]
**connectivityAuthorizationTerminationDate** | **number** | [Read-Only] The Connectivity Authorization Termination Date. | [optional] [default to undefined]
**systemDevelopmentLifeCycle** | **string** | [Read-Only] Indicate the date by which the System needs to be deployed to a production environment. VA only. | [optional] [default to undefined]
**isFISMAReportable** | **boolean** | [Read-Only] Is this IS reportable per Federal Information Security Management Act (FISMA) established requirements? VA only | [optional] [default to undefined]
**groupTagging** | **string** | [Read-Only] System Tags for enterprise level, to include CIO and CISO, tracking efforts. VA only. | [optional] [default to undefined]
**groupTagDescriptions** | **string** | [Read-Only] System Tag explanation(s) for enterprise level, to include CIO and CISO, tracking efforts. VA only. | [optional] [default to undefined]
**dadmsId** | **string** | [Read-Only] The system\&#39;s DADMS ID. USMC only. | [optional] [default to undefined]
**dadmsExpirationDate** | **number** | [Read-Only] Date the system expires in DADMS. USMC only. | [optional] [default to undefined]
**enclaveConnectivity** | **string** | [Read-Only] Identify the type of connectivity for the network/enclave, e.g., DISA circuit (NIPR, SIPR) or HPCMP circuit (DREN, SDREN, Outreach). Navy only. | [optional] [default to undefined]
**environmentType** | **string** | [Read-Only] Identify the primary computing environment for where the information system is deployed. Navy only. | [optional] [default to undefined]
**navyCommonControlProvider** | **boolean** | [Read-Only] Indicate whether the information system provides inheritable controls. Navy only | [optional] [default to undefined]
**navyCloudBroker** | **string** | [Read-Only] Identify the broker responsible for the delivery of commercial cloud services and capabilities. Refer to Navy Commercial Cloud Brokerage Policy. Navy Only | [optional] [default to undefined]
**cloudBrokerEmassId** | **number** | [Read-Only] The eMASS ID of the identified cloud broker. Navy only. | [optional] [default to undefined]
**cloudBrokerProvisionalAuthorizationAtd** | **number** | [Read-Only] The provisional authorization termination date of the identified cloud broker. Navy only | [optional] [default to undefined]
**navyJointAuthorization** | **boolean** | [Read-Only] Indicate whether this is a joint authorization being issued by two or more Authorizing Officials. Navy only | [optional] [default to undefined]
**nmciNgenClins** | **string** | [Read-Only] Provide all NMCI CLINs associated to the system/services within the authorization boundary. Navy only | [optional] [default to undefined]
**enterpriseLocations** | **string** | [Read-Only] Identify the Navy enterprise network where the information system is deployed. Navy only | [optional] [default to undefined]
**whitelistId** | **string** | [Read-Only] Systems that have public-facing components/presences are typically required to be documented and registered as part of Organzationally-approved whitelisting processes. | [optional] [default to undefined]
**whitelistInventory** | **string** | [Read-Only] Provide/upload the documentation that identifies or describes the components or aspects of the System that are public-facing (whitelisted). | [optional] [default to undefined]
**acquisitionCategory** | **string** | [Read-Only] Values include the following options (I,II,III) | [optional] [default to undefined]
**softwareCategory** | **string** | [Read-Only] Lists the software category. | [optional] [default to undefined]
**cybersecurityServiceProvider** | **string** | [Read-Only] Name of the system\&#39;s Cybersecurity Service Provider. | [optional] [default to undefined]
**cybersecurityServiceProviderExceptionJustification** | **string** | [Read-Only] If Not Applicable, provide the exception justification. | [optional] [default to undefined]
**maximumTolerableDowntime** | **string** | [Read-Only] MTD represents the total amount of time leaders/managers are willing to accept for a process outage or disruption. | [optional] [default to undefined]
**recoveryTimeObjective** | **string** | [Read-Only] RTO defines the maximum amount of time a system can remain unavailable before there is an unacceptable impact on other systems, supported business processes, and the MTD. | [optional] [default to undefined]
**recoveryPointObjective** | **string** | [Read-Only] RPO represents the point in time, prior to a disruption or system outage, to which mission/business data can be recovered (given the most recent backup copy of the data) after an outage. The system data/information owner determines an acceptable RPO in terms of amount of tolerable data loss before unacceptable impact occurs. | [optional] [default to undefined]
**businessImpactAnalysisRequired** | **boolean** | [Read-Only] Is a Business Impact Analysis in place that identifies critical business processes, MTD, RTO, and RPO? | [optional] [default to undefined]
**businessImpactAnalysisArtifact** | **string** | [Read-Only] Filename of the system\&#39;s Business Impact Analysis artifact. | [optional] [default to undefined]
**incidentResponsePlanRequired** | **boolean** | [Read-Only] Is there a Incident Response Plan in place for this system that provides the roadmap for implementing the incident response capability? | [optional] [default to undefined]
**incidentResponsePlanArtifact** | **string** | [Read-Only] Filename of the system\&#39;s Incident Response Plan artifact. | [optional] [default to undefined]
**disasterRecoveryPlanRequired** | **boolean** | [Read-Only] Is there a Disaster Recovery Plan in place for this system that addresses information system disruptions that require relocation? | [optional] [default to undefined]
**disasterRecoveryPlanArtifact** | **string** | [Read-Only] Filename of the system\&#39;s Disaster Recovery Plan artifact. | [optional] [default to undefined]
**privacyThresholdAnalysisCompleted** | **boolean** | [Read-Only] Indicate whether a Privacy Threshold Analysis (PTA) has been performed for this IS. | [optional] [default to undefined]
**privacyThresholdAnalysisDate** | **number** | [Read-Only] Date in which this sytem\&#39;s Privacy Threshold Analysis took place. | [optional] [default to undefined]
**privacyThresholdAnalysisArtifact** | **string** | [Read-Only] Filename of the system\&#39;s Privacy Threshold Analysis artifact. | [optional] [default to undefined]
**privacyActSystemOfRecordsNoticeRequired** | **boolean** | [Read-Only] Does this system require a Privacy Act System of Record Notice per DoD 5400.11-R? | [optional] [default to undefined]
**eAuthenticationRiskAssessmentRequired** | **boolean** | [Read-Only] Indicate whether an E-Authentication Risk Assessment has been performed for the system in accordance with OMB M-04-04. | [optional] [default to undefined]
**eAuthenticationRiskAssessmentDate** | **number** | [Read-Only] Date this system\&#39;s EAuthentication Risk Assessment took place. | [optional] [default to undefined]
**eAuthenticationRiskAssessmentArtifact** | **string** | [Read-Only] Filename of the system\&#39;s Privacy Threshold Analysis artifact. | [optional] [default to undefined]
**ipv4OnlyAssets** | **number** | [Read-Only] Identify the total number of assets associated with this boundary that are only on IPv4. | [optional] [default to undefined]
**ipv6OnlyAssets** | **number** | [Read-Only] Identify the total number of assets associated with this boundary that are only on IPv6. | [optional] [default to undefined]
**ipv4Ipv6DualStackAssets** | **number** | [Read-Only] Identify the total number of assets associated with this boundary that are operating on IPv4/IPv6 dual-stack. | [optional] [default to undefined]
**totalIpAssets** | **number** | [Read-Only] Total number of IPv4, IPv6, and dual-stack assets identified. Value calculated upon Save action | [optional] [default to undefined]
**originatingOrganization** | **string** | [Read-Only] Identify the organization that generated the existing authorization package, including (where applicable) individual points of contact. | [optional] [default to undefined]
**systemUseJustification** | **string** | [Read-Only] Provide a detailed justification as to why this system should be deployed and used within the requesting organization. | [optional] [default to undefined]
**systemUseJustificationArtifact** | **string** | [Read-Only] Filename of the System Use Justification Artifact, including the file extension. | [optional] [default to undefined]
**authorizationToUseStatus** | **string** | [Read-Only] The system\&#39;s Authority to Use Status. | [optional] [default to undefined]
**reciprocityAcceptanceStatus** | **string** | [Read-Only] The system\&#39;s Reciprocity Acceptance Status. Army IC only. | [optional] [default to undefined]
**useAuthorizationDate** | **number** | [Read-Only] The system\&#39;s Use Authorization Date. | [optional] [default to undefined]
**reciprocityAcceptanceDate** | **number** | [Read-Only] The system\&#39;s Reciprocity Acceptance Date. Army IC only. | [optional] [default to undefined]
**useAuthorizationTerminationDate** | **number** | [Read-Only] The system\&#39;s Use Authorization Termination Date. | [optional] [default to undefined]
**reciprocityAcceptanceTerminationDate** | **number** | [Read-Only] The system\&#39;s Reciprocity Acceptance Termination Date. Army IC only. | [optional] [default to undefined]
**termsConditionsForUseSummary** | **string** | [Read-Only] The system\&#39;s Terms / Conditions for Use Summary. | [optional] [default to undefined]
**termsConditionsForReciprocitySummary** | **string** | [Read-Only] The system\&#39;s Terms / Conditions for Reciprocity Summary. Army IC only. | [optional] [default to undefined]
**primaryMissionEssentialFunction** | **boolean** | [Read-Only] Annotate \&#39;Yes\&#39; if your system performs a Primary Mission Essential Function. VA only | [optional] [default to undefined]
**pmefDescription** | **string** | [Read-Only] The FIPS category \&quot;Availability\&quot; of this system must be marked \&quot;High\&quot; if the system is listed as a PMEF, and the RTO must be 12 hours or shorter. VA only | [optional] [default to undefined]
**missionEssentialFunction** | **boolean** | [Read-Only] Annotate \&quot;Yes\&quot; if your system performs a Mission Essential Function. VA only. | [optional] [default to undefined]
**mefDescription** | **string** | [Read-Only] MEFs are listed in the OIT Continuity Plan. VA Handbook 0322 will be updated with these MEFs. VA only. | [optional] [default to undefined]
**administration** | **string** | [Read-Only] Identify the administration that this information system supports. VA only. | [optional] [default to undefined]
**administrationOtherJustification** | **string** | [Read-Only] If the Administration field is set to \&quot;Other\&quot;, this free-text field becomes required. VA only. | [optional] [default to undefined]
**atcIatcGrantedDate** | **number** | [Read-Only] The date the Authority to Connect (ATC) or Interim Authority to Connect (IATC) was granted. | [optional] [default to undefined]
**atcIatcExpirationDate** | **number** | [Read-Only] The date the Authority to Connect (ATC) or Interim Authority to Connect (IATC) expires. | [optional] [default to undefined]
**atcIatcPendingItems** | **string** | [Read-Only] List of pending items required for the Authority to Connect (ATC) or Interim Authority to Connect (IATC). | [optional] [default to undefined]
**pendingItemsDueDate** | **number** | [Read-Only] The date the pending items are due. | [optional] [default to undefined]
**dodinnSystemId** | **boolean** | [Read-Only] A DoDIN-N system is all encompassing for the following: Navy networks, systems, sites, corporate assets, centrally managed programs, programs of record, standalone, excepted, enterprise, non-enterprise, cloud, NIPRNET, SIPRNET, GENSER Classified, Defense Research Engineering Network (DREN), Secret DREN (SDREN), connected to the DoDIN or through commercial lines that are owned, operated, leased, contracted, maintained, managed, administered, house Navy data, house Navy personally identifiable information, house Navy protected health information, or controlled unclassified information. The DoDIN-N also includes commercial information technology, weapons systems/program manager/program of record/platform information technology, and operational technology. Navy only. | [optional] [default to undefined]
**authorizationToUseConnectStatus** | **string** | [Read-Only] FCC CRMA/NAO approval for DoDIN-N operations. Navy only. | [optional] [default to undefined]
**useConnectAuthorizationDate** | **number** | [Read-Only] The Use/Connect Authorization Date. Navy only. | [optional] [default to undefined]
**useConnectAuthorizationTerminationDate** | **number** | [Read-Only] The Use/Connect Authorization Termination Date Navy only. | [optional] [default to undefined]
**termsConditionsForUseConnectSummary** | **string** | [Read-Only] Provide a description (if applicable) of any specific limitations or restrictions placed on the operation of the information system as part of the authorization to use/connect decision. Navy only. | [optional] [default to undefined]
**workstations** | **number** | [Read-Only] Identify the number of System Workstations. This data will be used for the National Industrial Security System (NISS) facility categorization. If field is not applicable enter \&quot;0\&quot;. NISP only. | [optional] [default to undefined]
**servers** | **number** | [Read-Only] Identify the number of System Servers. This data will be used for the National Industrial Security System (NISS) facility categorization. If field is not applicable enter \&quot;0\&quot;. NISP only. | [optional] [default to undefined]
**connectivityCcsd** | [**Array&lt;ConnectivityCcsd&gt;**](ConnectivityCcsd.md) |  | [optional] [default to undefined]

## Example

```typescript
import { Systems } from '@mitre/emass_client';

const instance: Systems = {
    registrationCompletionDate,
    systemLifeCycleAcquisitionPhase,
    specialType,
    specialTypeDescription,
    missionPortfolio,
    isNNPI,
    isRBC,
    isWaiver,
    programOffice,
    vramId,
    systemId,
    policy,
    registrationType,
    name,
    acronym,
    description,
    instance,
    owningOrganization,
    secondaryOrganization,
    versionReleaseNo,
    systemType,
    isNSS,
    isPublicFacing,
    coamsId,
    isTypeAuthorization,
    ditprId,
    apmsId,
    vasiId,
    authorizationStatus,
    authorizationDate,
    authorizationTerminationDate,
    authorizationLength,
    securityControlsAssessorExecutiveSummary,
    riskReviewExecutiveSummary,
    termsForAuth,
    securityPlanApprovalStatus,
    securityPlanApprovalDate,
    missionCriticality,
    geographicalAssociation,
    systemOwnershipControlled,
    governingMissionArea,
    primaryFunctionalArea,
    secondaryFunctionalArea,
    primaryControlSet,
    confidentiality,
    integrity,
    availability,
    appliedOverlays,
    appliedStigs,
    rmfActivity,
    crossDomainTicket,
    ditprDonId,
    mac,
    dodConfidentiality,
    contingencyPlanRequired,
    contingencyPlanArtifact,
    contingencyPlanTested,
    contingencyPlanTestDate,
    securityReviewRequired,
    securityReviewCompleted,
    securityReviewCompletionDate,
    nextSecurityReviewDueDate,
    hasOpenPoamItem,
    hasOpenPoamItem90to120PastScheduledCompletionDate,
    hasOpenPoamItem120PlusPastScheudledCompletionDate,
    impact,
    hasCUI,
    hasPII,
    hasPHI,
    ppsmRegistrationRequired,
    ppsmRegistryNumber,
    ppsmRegistrationExemptionJustification,
    interconnectedInformationSystemAndIdentifiers,
    privacyImpactAssessmentRequired,
    privacyImpactAssessmentStatus,
    privacyImpactAssessmentDate,
    privacyImpactAssessmentArtifact,
    userDefinedField1,
    userDefinedField2,
    userDefinedField3,
    userDefinedField4,
    userDefinedField5,
    currentRmfLifecycleStep,
    otherInformation,
    reportsForScorecard,
    highestSystemDataClassification,
    overallClassification,
    isHVA,
    isFinancialManagement,
    isReciprocity,
    reciprocityExemption,
    cloudComputing,
    cloudType,
    authorizationToConnectStatus,
    isSaaS,
    isPaaS,
    isIaaS,
    otherServiceModels,
    needDate,
    overallRiskScore,
    isHRR,
    connectivityAuthorizationDate,
    connectivityAuthorizationTerminationDate,
    systemDevelopmentLifeCycle,
    isFISMAReportable,
    groupTagging,
    groupTagDescriptions,
    dadmsId,
    dadmsExpirationDate,
    enclaveConnectivity,
    environmentType,
    navyCommonControlProvider,
    navyCloudBroker,
    cloudBrokerEmassId,
    cloudBrokerProvisionalAuthorizationAtd,
    navyJointAuthorization,
    nmciNgenClins,
    enterpriseLocations,
    whitelistId,
    whitelistInventory,
    acquisitionCategory,
    softwareCategory,
    cybersecurityServiceProvider,
    cybersecurityServiceProviderExceptionJustification,
    maximumTolerableDowntime,
    recoveryTimeObjective,
    recoveryPointObjective,
    businessImpactAnalysisRequired,
    businessImpactAnalysisArtifact,
    incidentResponsePlanRequired,
    incidentResponsePlanArtifact,
    disasterRecoveryPlanRequired,
    disasterRecoveryPlanArtifact,
    privacyThresholdAnalysisCompleted,
    privacyThresholdAnalysisDate,
    privacyThresholdAnalysisArtifact,
    privacyActSystemOfRecordsNoticeRequired,
    eAuthenticationRiskAssessmentRequired,
    eAuthenticationRiskAssessmentDate,
    eAuthenticationRiskAssessmentArtifact,
    ipv4OnlyAssets,
    ipv6OnlyAssets,
    ipv4Ipv6DualStackAssets,
    totalIpAssets,
    originatingOrganization,
    systemUseJustification,
    systemUseJustificationArtifact,
    authorizationToUseStatus,
    reciprocityAcceptanceStatus,
    useAuthorizationDate,
    reciprocityAcceptanceDate,
    useAuthorizationTerminationDate,
    reciprocityAcceptanceTerminationDate,
    termsConditionsForUseSummary,
    termsConditionsForReciprocitySummary,
    primaryMissionEssentialFunction,
    pmefDescription,
    missionEssentialFunction,
    mefDescription,
    administration,
    administrationOtherJustification,
    atcIatcGrantedDate,
    atcIatcExpirationDate,
    atcIatcPendingItems,
    pendingItemsDueDate,
    dodinnSystemId,
    authorizationToUseConnectStatus,
    useConnectAuthorizationDate,
    useConnectAuthorizationTerminationDate,
    termsConditionsForUseConnectSummary,
    workstations,
    servers,
    connectivityCcsd,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
