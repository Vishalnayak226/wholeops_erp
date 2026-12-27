# Wholeops ERP — Project Brain

<!-- GENERATED FILE - do not edit by hand. Edit docs/brain/brain.map.json instead. -->
> **Generated.** Which regions exist comes from [`brain.map.json`](brain.map.json); which files exist comes
> from the working tree; what calls what comes from `graphify-out/graph.json`. Edit the map, never this
> file, then run `pwsh docs/brain/update-brain.ps1`. How to do that is in [README.md](README.md).

Every part of this system, grouped into brain regions, wired by the call graph graphify actually extracted from the source.

| | |
|---|---|
| Graph built from commit | `8b8e1d56` |
| Brain redrawn | source graph 8b8e1d56 |
| Regions / lobes | 38 / 8 |
| Files in the working tree | 4187 (3264 of them parsed into the graph) |
| Files claimed by a region | **100.0%** |
| Symbols in the graph | 39048 |
| Cross-region relationships | 16923 extracted (95% inferred) + 8 declared by hand |

**Interactive version: [brain.html](brain.html)** — open it in a browser and click any region.

## How to read this

- A **lobe** is a layer of the system; a **region** is one area of responsibility inside it. Which files belong to which region is decided entirely by the `match` patterns in `brain.map.json`.
- A **thin arrow** is a real relationship graphify extracted from the source — a call, a type reference, a method, an embed — aggregated up to the region level. The number on it is how many such relationships cross that boundary, which is a measure of coupling, not of importance.
- A **thick `==>` arrow** is *declared by hand* in `brain.map.json`. These are the connections a call-graph extractor structurally cannot see: the browser talking to the server over HTTP, a script driving the binary, a connector reaching a third-party API. They are drawn differently on purpose — they are asserted, not measured.
- A **solid arrow** contains at least one relationship graphify parsed straight out of the source (`EXTRACTED`). A **dotted arrow** is one where *every* underlying relationship is `INFERRED` — graphify's heuristic guess. Dotted is the common case here, and that is a property of the extractor, not a defect in the code: it resolves calls within a file exactly and calls across files by name, and 95% of cross-region relationships are cross-file by definition. So: the shape of this map is reliable, any *single* dotted edge is a lead to confirm with grep before you rely on it, and a solid arrow is one graphify actually saw.
- `contains` edges are excluded everywhere: a file containing its own functions says nothing about how areas of the system relate.
- The test suite is a region but is deliberately left out of every wiring diagram and every count. Tests reach into everything, so drawing them would flatten the real structure into noise.

## 1. The whole brain, at lobe level

8 lobes. If you read one diagram, read this one.

```mermaid
flowchart LR
  n_cortex["Cortex — Interface<br/><small>264 files · 4307 symbols</small>"]
  n_brainstem["Brainstem — Kernel<br/><small>888 files · 3326 symbols</small>"]
  n_business["Functional Lobes — Business Operations<br/><small>886 files · 11232 symbols</small>"]
  n_peripheral["Peripheral Nerves — Integrations<br/><small>134 files · 2414 symbols</small>"]
  n_autonomic["Autonomic — Background & Reflexes<br/><small>45 files · 692 symbols</small>"]
  n_memory["Hippocampus — Written Memory<br/><small>609 files · 7340 symbols</small>"]
  n_motor["Motor Cortex — Build & Delivery<br/><small>93 files · 496 symbols</small>"]
  n_verification["Cerebellum — Verification<br/><small>1268 files · 6203 symbols</small>"]
  n_business -->|5483| n_brainstem
  n_business -->|1213| n_autonomic
  n_brainstem -->|777| n_business
  n_peripheral -->|679| n_brainstem
  n_peripheral -->|435| n_business
  n_business -->|424| n_peripheral
  n_brainstem -->|320| n_autonomic
  n_autonomic -->|233| n_brainstem
  n_cortex -->|201| n_brainstem
  n_autonomic -->|197| n_business
  n_peripheral -->|177| n_autonomic
  n_brainstem -.->|115| n_peripheral
  n_cortex -->|66| n_business
  n_autonomic -->|62| n_peripheral
  n_motor -->|35| n_brainstem
  n_cortex -.->|33| n_peripheral
  n_cortex -->|25| n_autonomic
  n_peripheral -.->|25| n_cortex
  n_business -.->|20| n_cortex
  n_memory -->|20| n_brainstem
  n_business -.->|18| n_memory
  n_motor -->|15| n_memory
  n_brainstem -->|12| n_memory
  n_memory -.->|12| n_autonomic
  n_memory -->|11| n_motor
  n_motor -.->|9| n_autonomic
  n_brainstem -.->|8| n_cortex
  n_memory -->|6| n_peripheral
  n_peripheral -.->|5| n_memory
  n_memory -.->|4| n_business
  n_motor -.->|3| n_business
  n_brainstem -.->|1| n_motor
  n_business -.->|1| n_motor
  n_cortex -.->|1| n_motor
  n_motor -.->|1| n_peripheral
  n_peripheral -.->|1| n_motor
  n_brainstem ==>|error envelope| n_cortex
  n_cortex ==>|HTTP/JSON| n_brainstem
  n_motor ==>|applies migrations| n_brainstem
  n_peripheral ==>|drains the queue| n_autonomic
  classDef n_cortex stroke:#2a78d6,stroke-width:3px;
  class n_cortex n_cortex;
  classDef n_brainstem stroke:#eb6834,stroke-width:3px;
  class n_brainstem n_brainstem;
  classDef n_business stroke:#1baf7a,stroke-width:3px;
  class n_business n_business;
  classDef n_peripheral stroke:#eda100,stroke-width:3px;
  class n_peripheral n_peripheral;
  classDef n_autonomic stroke:#e87ba4,stroke-width:3px;
  class n_autonomic n_autonomic;
  classDef n_memory stroke:#008300,stroke-width:3px;
  class n_memory n_memory;
  classDef n_motor stroke:#4a3aa7,stroke-width:3px;
  class n_motor n_motor;
  classDef n_verification stroke:#e34948,stroke-width:3px;
  class n_verification n_verification;
```

| Lobe | What it is | Regions | Files | Symbols | Wiring inside the lobe |
|---|---|---:|---:|---:|---:|
| **Cortex — Interface** | What the user sees and touches. Every business intent enters here. | 4 | 264 | 4307 | 7 |
| **Brainstem — Kernel** | Involuntary and non-negotiable. Every single request passes through here, whatever it is asking for. | 9 | 888 | 3326 | 1210 |
| **Functional Lobes — Business Operations** | The specialised areas. Each one owns a domain and can be licensed on its own. | 16 | 886 | 11232 | 4623 |
| **Peripheral Nerves — Integrations** | Contact with the outside world: storefronts, payment terminals, marketing clouds, third-party extensions. | 3 | 134 | 2414 | 20 |
| **Autonomic — Background & Reflexes** | Runs without anyone asking it to: outbox drain, pollers, alerting, scheduled sweeps. | 2 | 45 | 692 | 62 |
| **Hippocampus — Written Memory** | What this project knows about itself: the backlog, the ledger, the guides, the handover note. | 2 | 609 | 7340 | 353 |
| **Motor Cortex — Build & Delivery** | How the system actually moves: build, migrate, promote, back up, restore. | 1 | 93 | 496 | 0 |
| **Cerebellum — Verification** | Balance and correction. Kept out of the wiring diagrams on purpose — tests touch everything, so drawing them would grey out every real edge. | 1 | 1268 | 6203 | 0 |

## 2. Region map

Every region, grouped by lobe, with the connections of weight **12 or more**. The full set is in [brain.html](brain.html) and in §5 below.

```mermaid
flowchart LR
  subgraph n_g_cortex ["Cortex — Interface"]
    direction TB
    n_ui_shell["SPA Shell<br/><small>229 files · 4061 symbols</small>"]
    n_ui_offline["Offline Store & Device I/O<br/><small>1 file · 2 symbols</small>"]
    n_store_app["Store App (PWA)<br/><small>24 files · 244 symbols</small>"]
    n_industry_profiles["Industry Profiles<br/><small>10 files · 0 symbols</small>"]
  end
  subgraph n_g_brainstem ["Brainstem — Kernel"]
    direction TB
    n_http_edge["HTTP Edge & Middleware<br/><small>17 files · 154 symbols</small>"]
    n_api_errors["Error & Message Catalog<br/><small>7 files · 34 symbols</small>"]
    n_doc_kernel["Document Kernel<br/><small>47 files · 478 symbols</small>"]
    n_identity["Identity, RBAC & MFA<br/><small>57 files · 585 symbols</small>"]
    n_tenancy["Tenancy, Packaging & Settings<br/><small>102 files · 1233 symbols</small>"]
    n_approval["Approval Engine (maker-checker)<br/><small>13 files · 126 symbols</small>"]
    n_persistence["Persistence & Migrations<br/><small>582 files · 60 symbols</small>"]
    n_mixed_handlers["Cross-module API Handlers<br/><small>4 files · 131 symbols</small>"]
    n_security_program["Security Baseline & Attack Surface<br/><small>59 files · 525 symbols</small>"]
  end
  subgraph n_g_business ["Functional Lobes — Business Operations"]
    direction TB
    n_finance["Finance & General Ledger<br/><small>98 files · 1245 symbols</small>"]
    n_tax["Tax & Statutory<br/><small>25 files · 425 symbols</small>"]
    n_procurement["Procurement & Vendors<br/><small>81 files · 1181 symbols</small>"]
    n_inventory["Inventory & Planning<br/><small>92 files · 1190 symbols</small>"]
    n_wms["Warehouse Management (WMS)<br/><small>70 files · 715 symbols</small>"]
    n_oms["Orders & Fulfillment (OMS)<br/><small>63 files · 633 symbols</small>"]
    n_pos["Point of Sale<br/><small>75 files · 818 symbols</small>"]
    n_pim["Product Information (PIM)<br/><small>107 files · 1279 symbols</small>"]
    n_crm["CRM & Loyalty<br/><small>74 files · 944 symbols</small>"]
    n_hr["HR & Payroll<br/><small>24 files · 209 symbols</small>"]
    n_manufacturing["Manufacturing & MRP<br/><small>9 files · 133 symbols</small>"]
    n_assets["Fixed Assets, Service & Quality Management<br/><small>40 files · 479 symbols</small>"]
    n_expenses["Expense Management<br/><small>10 files · 86 symbols</small>"]
    n_reports["Reporting Engine<br/><small>63 files · 977 symbols</small>"]
    n_logistics["Shipping & Logistics<br/><small>9 files · 171 symbols</small>"]
    n_data_io["Bulk Data I/O<br/><small>46 files · 747 symbols</small>"]
  end
  subgraph n_g_peripheral ["Peripheral Nerves — Integrations"]
    direction TB
    n_connectors["Channel Connectors<br/><small>45 files · 741 symbols</small>"]
    n_printing["Device Printing (PrintBridge)<br/><small>42 files · 871 symbols</small>"]
    n_extensions["Extension Platform<br/><small>47 files · 802 symbols</small>"]
  end
  subgraph n_g_autonomic ["Autonomic — Background & Reflexes"]
    direction TB
    n_outbox["Event Outbox & Async Job Runner<br/><small>23 files · 410 symbols</small>"]
    n_observability["Logging, Alerting & Notifications<br/><small>22 files · 282 symbols</small>"]
  end
  subgraph n_g_memory ["Hippocampus — Written Memory"]
    direction TB
    n_docs_memory["Project Documentation<br/><small>602 files · 7220 symbols</small>"]
    n_brain["The Brain Map (this)<br/><small>7 files · 120 symbols</small>"]
  end
  subgraph n_g_motor ["Motor Cortex — Build & Delivery"]
    direction TB
    n_ops_tooling["Build, Deploy & Operate<br/><small>93 files · 496 symbols</small>"]
  end
  n_brain -->|350| n_docs_memory
  n_procurement -->|316| n_doc_kernel
  n_pim -.->|210| n_persistence
  n_wms -.->|210| n_persistence
  n_finance -.->|209| n_persistence
  n_pos -->|198| n_finance
  n_inventory -->|173| n_procurement
  n_inventory -.->|169| n_persistence
  n_finance -->|168| n_procurement
  n_procurement -->|166| n_finance
  n_finance -.->|164| n_doc_kernel
  n_procurement -.->|150| n_persistence
  n_inventory -.->|148| n_api_errors
  n_inventory -->|148| n_doc_kernel
  n_wms -.->|145| n_api_errors
  n_pim -.->|140| n_api_errors
  n_pos -.->|133| n_persistence
  n_procurement -.->|133| n_wms
  n_pim -.->|131| n_doc_kernel
  n_crm -.->|129| n_doc_kernel
  n_procurement -->|129| n_tax
  n_oms -.->|123| n_doc_kernel
  n_procurement -.->|122| n_api_errors
  n_mixed_handlers -.->|120| n_api_errors
  n_pim -->|115| n_outbox
  n_oms -.->|114| n_persistence
  n_finance -.->|110| n_api_errors
  n_assets -.->|107| n_procurement
  n_data_io -->|107| n_doc_kernel
  n_inventory -->|107| n_finance
  n_oms -.->|102| n_api_errors
  n_finance -.->|100| n_observability
  n_assets -->|97| n_finance
  n_doc_kernel -.->|97| n_persistence
  n_extensions -.->|97| n_api_errors
  n_finance -.->|95| n_wms
  n_assets -->|93| n_doc_kernel
  n_identity -.->|93| n_persistence
  n_connectors -.->|91| n_api_errors
  n_crm -->|90| n_tenancy
  n_identity -.->|90| n_api_errors
  n_wms -.->|90| n_observability
  n_inventory -->|88| n_wms
  n_procurement -->|85| n_data_io
  n_pim -->|82| n_procurement
  n_connectors -.->|80| n_persistence
  n_extensions -.->|80| n_persistence
  n_pos -.->|80| n_doc_kernel
  n_printing -->|79| n_procurement
  n_procurement -->|79| n_inventory
  n_reports -.->|79| n_persistence
  n_inventory -->|78| n_tenancy
  n_procurement -.->|78| n_observability
  n_assets -.->|74| n_persistence
  n_procurement -.->|73| n_tenancy
  n_oms -->|71| n_wms
  n_tenancy -.->|71| n_persistence
  n_mixed_handlers -->|70| n_pos
  n_pim -.->|70| n_observability
  n_doc_kernel -.->|68| n_procurement
  n_identity -.->|67| n_observability
  n_inventory -.->|67| n_observability
  n_oms -->|65| n_finance
  n_reports -->|64| n_identity
  n_assets -.->|63| n_api_errors
  n_oms -.->|63| n_observability
  n_pos -->|63| n_tax
  n_reports -->|62| n_procurement
  n_wms -.->|62| n_doc_kernel
  n_reports -->|61| n_finance
  n_wms -->|61| n_inventory
  n_crm -.->|60| n_persistence
  n_data_io -.->|60| n_api_errors
  n_oms -->|60| n_inventory
  n_oms -->|60| n_procurement
  n_security_program -->|60| n_observability
  n_pim -.->|59| n_tenancy
  n_pos -.->|59| n_api_errors
  n_connectors -->|58| n_outbox
  n_finance -.->|58| n_outbox
  n_outbox -->|58| n_pim
  n_pos -->|57| n_crm
  n_tax -.->|57| n_finance
  n_assets -.->|56| n_wms
  n_tenancy -.->|56| n_api_errors
  n_observability -.->|55| n_api_errors
  n_oms -->|55| n_tenancy
  n_crm -.->|54| n_procurement
  n_finance -.->|54| n_inventory
  n_procurement -.->|54| n_pim
  n_tax -->|54| n_procurement
  n_ui_shell -.->|54| n_tenancy
  n_data_io -.->|53| n_persistence
  n_tax -.->|53| n_persistence
  n_finance -.->|52| n_pim
  n_security_program -.->|52| n_persistence
  n_tax -->|52| n_doc_kernel
  n_inventory -.->|50| n_tax
  n_assets -->|49| n_outbox
  n_hr -.->|49| n_persistence
  n_connectors -.->|48| n_observability
  n_pos -->|48| n_inventory
  n_pos -->|47| n_tenancy
  n_printing -.->|47| n_doc_kernel
  n_doc_kernel -.->|46| n_api_errors
  n_inventory -.->|46| n_pim
  n_reports -->|46| n_outbox
  n_crm -->|45| n_finance
  n_crm -.->|45| n_observability
  n_crm -->|44| n_pos
  n_finance -->|44| n_tenancy
  n_identity -.->|44| n_tenancy
  n_oms -->|44| n_tax
  n_pim -->|44| n_data_io
  n_pos -.->|43| n_observability
  n_security_program -.->|43| n_api_errors
  n_connectors -->|42| n_oms
  n_assets -->|41| n_inventory
  n_finance -->|41| n_data_io
  n_finance -->|41| n_reports
  n_hr -.->|41| n_api_errors
  n_inventory -->|41| n_reports
  n_tax -.->|41| n_api_errors
  n_extensions -->|40| n_identity
  n_procurement -.->|39| n_outbox
  n_crm -.->|38| n_api_errors
  n_mixed_handlers -->|38| n_pim
  n_assets -.->|37| n_observability
  n_security_program -->|37| n_identity
  n_hr -.->|36| n_doc_kernel
  n_hr -->|36| n_identity
  n_wms -.->|36| n_extensions
  n_wms -.->|36| n_reports
  n_data_io -.->|35| n_finance
  n_data_io -->|35| n_identity
  n_logistics -->|35| n_connectors
  n_procurement -->|35| n_reports
  n_reports -.->|35| n_api_errors
  n_wms -->|35| n_procurement
  n_doc_kernel -->|34| n_identity
  n_doc_kernel -.->|34| n_pim
  n_manufacturing -->|34| n_finance
  n_tenancy -->|34| n_observability
  n_doc_kernel -->|33| n_tenancy
  n_inventory -->|33| n_oms
  n_mixed_handlers -->|33| n_data_io
  n_observability -->|33| n_outbox
  n_outbox -->|33| n_tenancy
  n_procurement -->|33| n_oms
  n_reports -->|33| n_tenancy
  n_assets -->|32| n_tenancy
  n_connectors -.->|32| n_identity
  n_connectors -->|32| n_pim
  n_data_io -.->|32| n_pim
  n_doc_kernel -->|32| n_inventory
  n_extensions -.->|32| n_observability
  n_finance -->|32| n_oms
  n_printing -.->|32| n_tax
  n_connectors -->|31| n_procurement
  n_connectors -.->|31| n_tenancy
  n_oms -->|31| n_outbox
  n_pos -.->|31| n_reports
  n_printing -.->|31| n_persistence
  n_crm -.->|30| n_outbox
  n_data_io -->|30| n_tenancy
  n_finance -->|30| n_tax
  n_identity -.->|30| n_security_program
  n_inventory -->|30| n_pos
  n_pim -->|30| n_identity
  n_pos -->|30| n_oms
  n_printing -.->|30| n_tenancy
  n_security_program -.->|30| n_outbox
  n_tenancy -.->|30| n_outbox
  n_doc_kernel -.->|29| n_wms
  n_inventory -.->|29| n_approval
  n_manufacturing -.->|29| n_api_errors
  n_manufacturing -->|29| n_inventory
  n_outbox -.->|29| n_observability
  n_pim -->|29| n_connectors
  n_pos -.->|29| n_procurement
  n_procurement -->|29| n_printing
  n_finance -.->|28| n_approval
  n_inventory -->|28| n_identity
  n_manufacturing -.->|28| n_persistence
  n_wms -->|28| n_outbox
  n_crm -.->|27| n_tax
  n_doc_kernel -.->|27| n_tax
  n_inventory -->|27| n_outbox
  n_manufacturing -->|27| n_procurement
  n_pim -->|27| n_inventory
  n_procurement -.->|27| n_approval
  n_tenancy -->|27| n_doc_kernel
  n_tenancy -.->|27| n_tax
  n_ui_shell -.->|27| n_printing
  n_data_io -.->|26| n_procurement
  n_extensions -->|26| n_outbox
  n_finance -->|26| n_pos
  n_hr -.->|26| n_wms
  n_reports -.->|26| n_doc_kernel
  n_tenancy -.->|26| n_identity
  n_crm -.->|25| n_wms
  n_observability -.->|25| n_persistence
  n_pim -.->|25| n_finance
  n_printing -.->|25| n_wms
  n_security_program -.->|25| n_tenancy
  n_store_app -.->|25| n_api_errors
  n_store_app -.->|25| n_persistence
  n_tax -.->|25| n_observability
  n_tax -->|25| n_printing
  n_data_io -->|24| n_printing
  n_mixed_handlers -.->|24| n_inventory
  n_oms -->|24| n_pos
  n_pos -.->|24| n_wms
  n_printing -.->|24| n_ui_shell
  n_procurement -->|24| n_identity
  n_ui_shell -->|24| n_identity
  n_crm -->|23| n_approval
  n_crm -->|23| n_reports
  n_extensions -.->|23| n_tenancy
  n_hr -.->|23| n_outbox
  n_logistics -.->|23| n_oms
  n_outbox -.->|23| n_persistence
  n_tenancy -.->|23| n_extensions
  n_observability -->|22| n_reports
  n_outbox -.->|22| n_extensions
  n_printing -->|22| n_pim
  n_crm -.->|21| n_extensions
  n_doc_kernel -.->|21| n_finance
  n_http_edge -.->|21| n_identity
  n_oms -->|21| n_connectors
  n_tenancy -.->|21| n_finance
  n_data_io -->|20| n_inventory
  n_data_io -.->|20| n_observability
  n_http_edge -.->|20| n_tenancy
  n_logistics -.->|20| n_extensions
  n_mixed_handlers -.->|20| n_identity
  n_oms -.->|20| n_pim
  n_store_app -->|20| n_identity
  n_tax -.->|20| n_outbox
  n_approval -.->|19| n_persistence
  n_data_io -->|19| n_outbox
  n_doc_kernel -.->|19| n_observability
  n_expenses -.->|19| n_api_errors
  n_extensions -->|19| n_reports
  n_http_edge -->|19| n_outbox
  n_oms -.->|19| n_logistics
  n_assets -->|18| n_reports
  n_connectors -->|18| n_tax
  n_data_io -.->|18| n_security_program
  n_expenses -.->|18| n_persistence
  n_identity -.->|18| n_extensions
  n_logistics -.->|18| n_persistence
  n_procurement -->|18| n_assets
  n_reports -.->|18| n_inventory
  n_reports -.->|18| n_pim
  n_tax -.->|18| n_tenancy
  n_wms -->|18| n_oms
  n_approval -->|17| n_tenancy
  n_extensions -.->|17| n_http_edge
  n_http_edge -.->|17| n_api_errors
  n_logistics -.->|17| n_observability
  n_manufacturing -.->|17| n_doc_kernel
  n_oms -->|17| n_identity
  n_outbox -.->|17| n_printing
  n_printing -.->|17| n_api_errors
  n_reports -.->|17| n_tax
  n_store_app -.->|17| n_observability
  n_store_app -.->|17| n_procurement
  n_tax -.->|17| n_wms
  n_http_edge -.->|16| n_extensions
  n_inventory -.->|16| n_assets
  n_manufacturing -.->|16| n_wms
  n_ops_tooling -->|16| n_identity
  n_pim -.->|16| n_printing
  n_pos -.->|16| n_pim
  n_printing -.->|16| n_finance
  n_security_program -.->|16| n_extensions
  n_tenancy -.->|16| n_http_edge
  n_wms -->|16| n_tenancy
  n_http_edge -.->|15| n_security_program
  n_manufacturing -.->|15| n_observability
  n_manufacturing -.->|15| n_tax
  n_observability -.->|15| n_doc_kernel
  n_observability -.->|15| n_logistics
  n_oms -->|15| n_reports
  n_ops_tooling -->|15| n_docs_memory
  n_pos -.->|15| n_outbox
  n_reports -.->|15| n_observability
  n_wms -.->|15| n_finance
  n_assets -->|14| n_identity
  n_assets -.->|14| n_store_app
  n_connectors -->|14| n_crm
  n_crm -.->|14| n_printing
  n_doc_kernel -.->|14| n_pos
  n_hr -.->|14| n_tenancy
  n_logistics -.->|14| n_doc_kernel
  n_mixed_handlers -.->|14| n_observability
  n_observability -->|14| n_tenancy
  n_oms -->|14| n_crm
  n_outbox -.->|14| n_api_errors
  n_outbox -.->|14| n_doc_kernel
  n_outbox -->|14| n_identity
  n_procurement -.->|14| n_extensions
  n_approval -.->|13| n_finance
  n_connectors -.->|13| n_extensions
  n_expenses -.->|13| n_doc_kernel
  n_finance -.->|13| n_extensions
  n_identity -->|13| n_doc_kernel
  n_identity -.->|13| n_pim
  n_logistics -.->|13| n_api_errors
  n_mixed_handlers -.->|13| n_approval
  n_pim -.->|13| n_approval
  n_pim -.->|13| n_reports
  n_pos -.->|13| n_identity
  n_tenancy -->|13| n_security_program
  n_approval -.->|12| n_procurement
  n_connectors -->|12| n_finance
  n_connectors -.->|12| n_http_edge
  n_connectors -.->|12| n_security_program
  n_doc_kernel -->|12| n_approval
  n_finance -->|12| n_crm
  n_hr -.->|12| n_finance
  n_http_edge -.->|12| n_finance
  n_http_edge -.->|12| n_observability
  n_inventory -.->|12| n_extensions
  n_observability -.->|12| n_finance
  n_observability -->|12| n_inventory
  n_observability -.->|12| n_procurement
  n_observability -->|12| n_security_program
  n_pim -->|12| n_oms
  n_pos -.->|12| n_extensions
  n_tenancy -.->|12| n_pim
  n_ui_shell ==>|HTTP/JSON| n_http_edge
  n_api_errors ==>|error envelope| n_ui_shell
  n_ui_offline ==>|queued replay| n_http_edge
  n_industry_profiles ==>|loaded at runtime| n_doc_kernel
  n_connectors ==>|drains the queue| n_outbox
  n_ops_tooling ==>|applies migrations| n_persistence
  n_ops_tooling ==>|builds & restarts| n_http_edge
  n_brain ==>|keeps in sync| n_docs_memory
  classDef n_cortex stroke:#2a78d6,stroke-width:2px;
  class n_ui_shell,n_ui_offline,n_store_app,n_industry_profiles n_cortex;
  classDef n_brainstem stroke:#eb6834,stroke-width:2px;
  class n_http_edge,n_api_errors,n_doc_kernel,n_identity,n_tenancy,n_approval,n_persistence,n_mixed_handlers,n_security_program n_brainstem;
  classDef n_business stroke:#1baf7a,stroke-width:2px;
  class n_finance,n_tax,n_procurement,n_inventory,n_wms,n_oms,n_pos,n_pim,n_crm,n_hr,n_manufacturing,n_assets,n_expenses,n_reports,n_logistics,n_data_io n_business;
  classDef n_peripheral stroke:#eda100,stroke-width:2px;
  class n_connectors,n_printing,n_extensions n_peripheral;
  classDef n_autonomic stroke:#e87ba4,stroke-width:2px;
  class n_outbox,n_observability n_autonomic;
  classDef n_memory stroke:#008300,stroke-width:2px;
  class n_docs_memory,n_brain n_memory;
  classDef n_motor stroke:#4a3aa7,stroke-width:2px;
  class n_ops_tooling n_motor;
```

### 2b. The same map with the universal hubs removed

**Error & Message Catalog**, **Persistence & Migrations**, **Logging, Alerting & Notifications** are reached from nearly every region — which is the point of them, but it means they dominate the diagram above and hide everything else. Take them out and what is left is how the business areas actually relate to each other.

```mermaid
flowchart LR
  subgraph n_g_cortex ["Cortex — Interface"]
    direction TB
    n_ui_shell["SPA Shell<br/><small>229 files · 4061 symbols</small>"]
    n_ui_offline["Offline Store & Device I/O<br/><small>1 file · 2 symbols</small>"]
    n_store_app["Store App (PWA)<br/><small>24 files · 244 symbols</small>"]
    n_industry_profiles["Industry Profiles<br/><small>10 files · 0 symbols</small>"]
  end
  subgraph n_g_brainstem ["Brainstem — Kernel"]
    direction TB
    n_http_edge["HTTP Edge & Middleware<br/><small>17 files · 154 symbols</small>"]
    n_doc_kernel["Document Kernel<br/><small>47 files · 478 symbols</small>"]
    n_identity["Identity, RBAC & MFA<br/><small>57 files · 585 symbols</small>"]
    n_tenancy["Tenancy, Packaging & Settings<br/><small>102 files · 1233 symbols</small>"]
    n_approval["Approval Engine (maker-checker)<br/><small>13 files · 126 symbols</small>"]
    n_mixed_handlers["Cross-module API Handlers<br/><small>4 files · 131 symbols</small>"]
    n_security_program["Security Baseline & Attack Surface<br/><small>59 files · 525 symbols</small>"]
  end
  subgraph n_g_business ["Functional Lobes — Business Operations"]
    direction TB
    n_finance["Finance & General Ledger<br/><small>98 files · 1245 symbols</small>"]
    n_tax["Tax & Statutory<br/><small>25 files · 425 symbols</small>"]
    n_procurement["Procurement & Vendors<br/><small>81 files · 1181 symbols</small>"]
    n_inventory["Inventory & Planning<br/><small>92 files · 1190 symbols</small>"]
    n_wms["Warehouse Management (WMS)<br/><small>70 files · 715 symbols</small>"]
    n_oms["Orders & Fulfillment (OMS)<br/><small>63 files · 633 symbols</small>"]
    n_pos["Point of Sale<br/><small>75 files · 818 symbols</small>"]
    n_pim["Product Information (PIM)<br/><small>107 files · 1279 symbols</small>"]
    n_crm["CRM & Loyalty<br/><small>74 files · 944 symbols</small>"]
    n_hr["HR & Payroll<br/><small>24 files · 209 symbols</small>"]
    n_manufacturing["Manufacturing & MRP<br/><small>9 files · 133 symbols</small>"]
    n_assets["Fixed Assets, Service & Quality Management<br/><small>40 files · 479 symbols</small>"]
    n_expenses["Expense Management<br/><small>10 files · 86 symbols</small>"]
    n_reports["Reporting Engine<br/><small>63 files · 977 symbols</small>"]
    n_logistics["Shipping & Logistics<br/><small>9 files · 171 symbols</small>"]
    n_data_io["Bulk Data I/O<br/><small>46 files · 747 symbols</small>"]
  end
  subgraph n_g_peripheral ["Peripheral Nerves — Integrations"]
    direction TB
    n_connectors["Channel Connectors<br/><small>45 files · 741 symbols</small>"]
    n_printing["Device Printing (PrintBridge)<br/><small>42 files · 871 symbols</small>"]
    n_extensions["Extension Platform<br/><small>47 files · 802 symbols</small>"]
  end
  subgraph n_g_autonomic ["Autonomic — Background & Reflexes"]
    direction TB
    n_outbox["Event Outbox & Async Job Runner<br/><small>23 files · 410 symbols</small>"]
  end
  subgraph n_g_memory ["Hippocampus — Written Memory"]
    direction TB
    n_docs_memory["Project Documentation<br/><small>602 files · 7220 symbols</small>"]
    n_brain["The Brain Map (this)<br/><small>7 files · 120 symbols</small>"]
  end
  subgraph n_g_motor ["Motor Cortex — Build & Delivery"]
    direction TB
    n_ops_tooling["Build, Deploy & Operate<br/><small>93 files · 496 symbols</small>"]
  end
  n_brain -->|350| n_docs_memory
  n_procurement -->|316| n_doc_kernel
  n_pos -->|198| n_finance
  n_inventory -->|173| n_procurement
  n_finance -->|168| n_procurement
  n_procurement -->|166| n_finance
  n_finance -.->|164| n_doc_kernel
  n_inventory -->|148| n_doc_kernel
  n_procurement -.->|133| n_wms
  n_pim -.->|131| n_doc_kernel
  n_crm -.->|129| n_doc_kernel
  n_procurement -->|129| n_tax
  n_oms -.->|123| n_doc_kernel
  n_pim -->|115| n_outbox
  n_assets -.->|107| n_procurement
  n_data_io -->|107| n_doc_kernel
  n_inventory -->|107| n_finance
  n_assets -->|97| n_finance
  n_finance -.->|95| n_wms
  n_assets -->|93| n_doc_kernel
  n_crm -->|90| n_tenancy
  n_inventory -->|88| n_wms
  n_procurement -->|85| n_data_io
  n_pim -->|82| n_procurement
  n_pos -.->|80| n_doc_kernel
  n_printing -->|79| n_procurement
  n_procurement -->|79| n_inventory
  n_inventory -->|78| n_tenancy
  n_procurement -.->|73| n_tenancy
  n_oms -->|71| n_wms
  n_mixed_handlers -->|70| n_pos
  n_doc_kernel -.->|68| n_procurement
  n_oms -->|65| n_finance
  n_reports -->|64| n_identity
  n_pos -->|63| n_tax
  n_reports -->|62| n_procurement
  n_wms -.->|62| n_doc_kernel
  n_reports -->|61| n_finance
  n_wms -->|61| n_inventory
  n_oms -->|60| n_inventory
  n_oms -->|60| n_procurement
  n_pim -.->|59| n_tenancy
  n_connectors -->|58| n_outbox
  n_finance -.->|58| n_outbox
  n_outbox -->|58| n_pim
  n_pos -->|57| n_crm
  n_tax -.->|57| n_finance
  n_assets -.->|56| n_wms
  n_oms -->|55| n_tenancy
  n_crm -.->|54| n_procurement
  n_finance -.->|54| n_inventory
  n_procurement -.->|54| n_pim
  n_tax -->|54| n_procurement
  n_ui_shell -.->|54| n_tenancy
  n_finance -.->|52| n_pim
  n_tax -->|52| n_doc_kernel
  n_inventory -.->|50| n_tax
  n_assets -->|49| n_outbox
  n_pos -->|48| n_inventory
  n_pos -->|47| n_tenancy
  n_printing -.->|47| n_doc_kernel
  n_inventory -.->|46| n_pim
  n_reports -->|46| n_outbox
  n_crm -->|45| n_finance
  n_crm -->|44| n_pos
  n_finance -->|44| n_tenancy
  n_identity -.->|44| n_tenancy
  n_oms -->|44| n_tax
  n_pim -->|44| n_data_io
  n_connectors -->|42| n_oms
  n_assets -->|41| n_inventory
  n_finance -->|41| n_data_io
  n_finance -->|41| n_reports
  n_inventory -->|41| n_reports
  n_extensions -->|40| n_identity
  n_procurement -.->|39| n_outbox
  n_mixed_handlers -->|38| n_pim
  n_security_program -->|37| n_identity
  n_hr -.->|36| n_doc_kernel
  n_hr -->|36| n_identity
  n_wms -.->|36| n_extensions
  n_wms -.->|36| n_reports
  n_data_io -.->|35| n_finance
  n_data_io -->|35| n_identity
  n_logistics -->|35| n_connectors
  n_procurement -->|35| n_reports
  n_wms -->|35| n_procurement
  n_doc_kernel -->|34| n_identity
  n_doc_kernel -.->|34| n_pim
  n_manufacturing -->|34| n_finance
  n_doc_kernel -->|33| n_tenancy
  n_inventory -->|33| n_oms
  n_mixed_handlers -->|33| n_data_io
  n_outbox -->|33| n_tenancy
  n_procurement -->|33| n_oms
  n_reports -->|33| n_tenancy
  n_assets -->|32| n_tenancy
  n_connectors -.->|32| n_identity
  n_connectors -->|32| n_pim
  n_data_io -.->|32| n_pim
  n_doc_kernel -->|32| n_inventory
  n_finance -->|32| n_oms
  n_printing -.->|32| n_tax
  n_connectors -->|31| n_procurement
  n_connectors -.->|31| n_tenancy
  n_oms -->|31| n_outbox
  n_pos -.->|31| n_reports
  n_crm -.->|30| n_outbox
  n_data_io -->|30| n_tenancy
  n_finance -->|30| n_tax
  n_identity -.->|30| n_security_program
  n_inventory -->|30| n_pos
  n_pim -->|30| n_identity
  n_pos -->|30| n_oms
  n_printing -.->|30| n_tenancy
  n_security_program -.->|30| n_outbox
  n_tenancy -.->|30| n_outbox
  n_doc_kernel -.->|29| n_wms
  n_inventory -.->|29| n_approval
  n_manufacturing -->|29| n_inventory
  n_pim -->|29| n_connectors
  n_pos -.->|29| n_procurement
  n_procurement -->|29| n_printing
  n_finance -.->|28| n_approval
  n_inventory -->|28| n_identity
  n_wms -->|28| n_outbox
  n_crm -.->|27| n_tax
  n_doc_kernel -.->|27| n_tax
  n_inventory -->|27| n_outbox
  n_manufacturing -->|27| n_procurement
  n_pim -->|27| n_inventory
  n_procurement -.->|27| n_approval
  n_tenancy -->|27| n_doc_kernel
  n_tenancy -.->|27| n_tax
  n_ui_shell -.->|27| n_printing
  n_data_io -.->|26| n_procurement
  n_extensions -->|26| n_outbox
  n_finance -->|26| n_pos
  n_hr -.->|26| n_wms
  n_reports -.->|26| n_doc_kernel
  n_tenancy -.->|26| n_identity
  n_crm -.->|25| n_wms
  n_pim -.->|25| n_finance
  n_printing -.->|25| n_wms
  n_security_program -.->|25| n_tenancy
  n_tax -->|25| n_printing
  n_data_io -->|24| n_printing
  n_mixed_handlers -.->|24| n_inventory
  n_oms -->|24| n_pos
  n_pos -.->|24| n_wms
  n_printing -.->|24| n_ui_shell
  n_procurement -->|24| n_identity
  n_ui_shell -->|24| n_identity
  n_crm -->|23| n_approval
  n_crm -->|23| n_reports
  n_extensions -.->|23| n_tenancy
  n_hr -.->|23| n_outbox
  n_logistics -.->|23| n_oms
  n_tenancy -.->|23| n_extensions
  n_outbox -.->|22| n_extensions
  n_printing -->|22| n_pim
  n_crm -.->|21| n_extensions
  n_doc_kernel -.->|21| n_finance
  n_http_edge -.->|21| n_identity
  n_oms -->|21| n_connectors
  n_tenancy -.->|21| n_finance
  n_data_io -->|20| n_inventory
  n_http_edge -.->|20| n_tenancy
  n_logistics -.->|20| n_extensions
  n_mixed_handlers -.->|20| n_identity
  n_oms -.->|20| n_pim
  n_store_app -->|20| n_identity
  n_tax -.->|20| n_outbox
  n_data_io -->|19| n_outbox
  n_extensions -->|19| n_reports
  n_http_edge -->|19| n_outbox
  n_oms -.->|19| n_logistics
  n_assets -->|18| n_reports
  n_connectors -->|18| n_tax
  n_data_io -.->|18| n_security_program
  n_identity -.->|18| n_extensions
  n_procurement -->|18| n_assets
  n_reports -.->|18| n_inventory
  n_reports -.->|18| n_pim
  n_tax -.->|18| n_tenancy
  n_wms -->|18| n_oms
  n_approval -->|17| n_tenancy
  n_extensions -.->|17| n_http_edge
  n_manufacturing -.->|17| n_doc_kernel
  n_oms -->|17| n_identity
  n_outbox -.->|17| n_printing
  n_reports -.->|17| n_tax
  n_store_app -.->|17| n_procurement
  n_tax -.->|17| n_wms
  n_http_edge -.->|16| n_extensions
  n_inventory -.->|16| n_assets
  n_manufacturing -.->|16| n_wms
  n_ops_tooling -->|16| n_identity
  n_pim -.->|16| n_printing
  n_pos -.->|16| n_pim
  n_printing -.->|16| n_finance
  n_security_program -.->|16| n_extensions
  n_tenancy -.->|16| n_http_edge
  n_wms -->|16| n_tenancy
  n_http_edge -.->|15| n_security_program
  n_manufacturing -.->|15| n_tax
  n_oms -->|15| n_reports
  n_ops_tooling -->|15| n_docs_memory
  n_pos -.->|15| n_outbox
  n_wms -.->|15| n_finance
  n_assets -->|14| n_identity
  n_assets -.->|14| n_store_app
  n_connectors -->|14| n_crm
  n_crm -.->|14| n_printing
  n_doc_kernel -.->|14| n_pos
  n_hr -.->|14| n_tenancy
  n_logistics -.->|14| n_doc_kernel
  n_oms -->|14| n_crm
  n_outbox -.->|14| n_doc_kernel
  n_outbox -->|14| n_identity
  n_procurement -.->|14| n_extensions
  n_approval -.->|13| n_finance
  n_connectors -.->|13| n_extensions
  n_expenses -.->|13| n_doc_kernel
  n_finance -.->|13| n_extensions
  n_identity -->|13| n_doc_kernel
  n_identity -.->|13| n_pim
  n_mixed_handlers -.->|13| n_approval
  n_pim -.->|13| n_approval
  n_pim -.->|13| n_reports
  n_pos -.->|13| n_identity
  n_tenancy -->|13| n_security_program
  n_approval -.->|12| n_procurement
  n_connectors -->|12| n_finance
  n_connectors -.->|12| n_http_edge
  n_connectors -.->|12| n_security_program
  n_doc_kernel -->|12| n_approval
  n_finance -->|12| n_crm
  n_hr -.->|12| n_finance
  n_http_edge -.->|12| n_finance
  n_inventory -.->|12| n_extensions
  n_pim -->|12| n_oms
  n_pos -.->|12| n_extensions
  n_tenancy -.->|12| n_pim
  n_assets -->|11| n_tax
  n_connectors -.->|11| n_doc_kernel
  n_docs_memory -.->|11| n_outbox
  n_expenses -.->|11| n_finance
  n_expenses -.->|11| n_tenancy
  n_finance -.->|11| n_assets
  n_hr -.->|11| n_tax
  n_manufacturing -.->|11| n_tenancy
  n_pos -.->|11| n_approval
  n_printing -.->|11| n_pos
  n_reports -.->|11| n_printing
  n_store_app -->|11| n_wms
  n_tenancy -->|11| n_procurement
  n_connectors -.->|10| n_inventory
  n_crm -->|10| n_connectors
  n_crm -.->|10| n_pim
  n_doc_kernel -.->|10| n_assets
  n_doc_kernel -.->|10| n_crm
  n_doc_kernel -->|10| n_data_io
  n_docs_memory -->|10| n_security_program
  n_extensions -->|10| n_doc_kernel
  n_http_edge -.->|10| n_pim
  n_identity -.->|10| n_outbox
  n_mixed_handlers -.->|10| n_finance
  n_outbox -.->|10| n_finance
  n_pim -.->|10| n_http_edge
  n_store_app -.->|10| n_tenancy
  n_ui_shell -.->|10| n_doc_kernel
  n_wms -->|10| n_identity
  n_data_io -->|9| n_approval
  n_doc_kernel -.->|9| n_hr
  n_doc_kernel -.->|9| n_outbox
  n_inventory -->|9| n_data_io
  n_inventory -.->|9| n_manufacturing
  n_mixed_handlers -.->|9| n_http_edge
  n_mixed_handlers -.->|9| n_procurement
  n_mixed_handlers -.->|9| n_reports
  n_ops_tooling -.->|9| n_outbox
  n_pim -.->|9| n_wms
  n_procurement -.->|9| n_http_edge
  n_store_app -.->|9| n_inventory
  n_tax -.->|9| n_reports
  n_approval -.->|8| n_pim
  n_assets -.->|8| n_pim
  n_docs_memory -->|8| n_ops_tooling
  n_expenses -.->|8| n_wms
  n_logistics -->|8| n_outbox
  n_mixed_handlers -.->|8| n_doc_kernel
  n_oms -.->|8| n_http_edge
  n_outbox -.->|8| n_procurement
  n_outbox -.->|8| n_reports
  n_pim -.->|8| n_extensions
  n_printing -.->|8| n_oms
  n_store_app -->|8| n_doc_kernel
  n_store_app -.->|8| n_finance
  n_store_app -->|8| n_outbox
  n_tenancy -->|8| n_pos
  n_wms -.->|8| n_assets
  n_approval -->|7| n_identity
  n_crm -.->|7| n_assets
  n_crm -.->|7| n_inventory
  n_data_io -.->|7| n_extensions
  n_expenses -.->|7| n_procurement
  n_extensions -.->|7| n_finance
  n_finance -.->|7| n_connectors
  n_identity -->|7| n_hr
  n_identity -.->|7| n_pos
  n_inventory -.->|7| n_http_edge
  n_logistics -.->|7| n_finance
  n_mixed_handlers -.->|7| n_extensions
  n_oms -.->|7| n_extensions
  n_pim -.->|7| n_expenses
  n_pim -.->|7| n_security_program
  n_reports -.->|7| n_extensions
  n_reports -.->|7| n_pos
  n_tax -.->|7| n_inventory
  n_tenancy -.->|7| n_expenses
  n_approval -.->|6| n_doc_kernel
  n_connectors -.->|6| n_logistics
  n_crm -->|6| n_identity
  n_crm -.->|6| n_oms
  n_data_io -.->|6| n_mixed_handlers
  n_doc_kernel -.->|6| n_expenses
  n_doc_kernel -.->|6| n_http_edge
  n_doc_kernel -->|6| n_reports
  n_finance -.->|6| n_identity
  n_finance -->|6| n_security_program
  n_http_edge -.->|6| n_inventory
  n_http_edge -.->|6| n_reports
  n_inventory -.->|6| n_docs_memory
  n_inventory -.->|6| n_printing
  n_mixed_handlers -.->|6| n_crm
  n_outbox -.->|6| n_security_program
  n_pim -.->|6| n_mixed_handlers
  n_pim -.->|6| n_pos
  n_pos -->|6| n_data_io
  n_pos -->|6| n_printing
  n_printing -.->|6| n_outbox
  n_reports -.->|6| n_crm
  n_reports -.->|6| n_security_program
  n_security_program -.->|6| n_http_edge
  n_tax -.->|6| n_approval
  n_tenancy -->|6| n_inventory
  n_tenancy -.->|6| n_oms
  n_ui_shell -.->|6| n_finance
  n_wms -.->|6| n_pim
  n_approval -.->|5| n_outbox
  n_data_io -.->|5| n_reports
  n_data_io -.->|5| n_tax
  n_doc_kernel -.->|5| n_oms
  n_extensions -->|5| n_approval
  n_extensions -.->|5| n_inventory
  n_extensions -.->|5| n_pim
  n_finance -.->|5| n_http_edge
  n_hr -.->|5| n_pim
  n_hr -.->|5| n_procurement
  n_hr -.->|5| n_reports
  n_http_edge -.->|5| n_assets
  n_http_edge -.->|5| n_connectors
  n_identity -.->|5| n_approval
  n_identity -.->|5| n_crm
  n_identity -.->|5| n_http_edge
  n_logistics -.->|5| n_procurement
  n_logistics -.->|5| n_wms
  n_mixed_handlers -.->|5| n_security_program
  n_oms -->|5| n_data_io
  n_ops_tooling -.->|5| n_http_edge
  n_outbox -.->|5| n_data_io
  n_procurement -.->|5| n_pos
  n_reports -.->|5| n_wms
  n_security_program -->|5| n_reports
  n_tax -.->|5| n_connectors
  n_tax -.->|5| n_oms
  n_tenancy -.->|5| n_connectors
  n_tenancy -->|5| n_reports
  n_ui_shell -.->|5| n_approval
  n_approval -.->|4| n_crm
  n_approval -.->|4| n_inventory
  n_approval -.->|4| n_reports
  n_assets -.->|4| n_extensions
  n_connectors -.->|4| n_data_io
  n_connectors -.->|4| n_pos
  n_connectors -.->|4| n_wms
  n_data_io -.->|4| n_docs_memory
  n_data_io -.->|4| n_expenses
  n_data_io -.->|4| n_wms
  n_doc_kernel -.->|4| n_extensions
  n_expenses -->|4| n_identity
  n_expenses -.->|4| n_outbox
  n_extensions -.->|4| n_connectors
  n_extensions -.->|4| n_security_program
  n_hr -.->|4| n_inventory
  n_http_edge -.->|4| n_oms
  n_identity -->|4| n_inventory
  n_identity -.->|4| n_procurement
  n_logistics -.->|4| n_inventory
  n_logistics -->|4| n_printing
  n_logistics -.->|4| n_tenancy
  n_ops_tooling -.->|4| n_security_program
  n_pos -.->|4| n_assets
  n_printing -.->|4| n_crm
  n_printing -.->|4| n_inventory
  n_printing -.->|4| n_manufacturing
  n_procurement -.->|4| n_crm
  n_procurement -.->|4| n_hr
  n_security_program -.->|4| n_data_io
  n_security_program -.->|4| n_finance
  n_security_program -.->|4| n_pim
  n_tax -.->|4| n_extensions
  n_tax -.->|4| n_identity
  n_ui_shell -.->|4| n_store_app
  n_wms -.->|4| n_pos
  n_approval -.->|3| n_wms
  n_assets -.->|3| n_hr
  n_assets -.->|3| n_oms
  n_brain -->|3| n_ops_tooling
  n_data_io -.->|3| n_connectors
  n_data_io -.->|3| n_crm
  n_doc_kernel -.->|3| n_security_program
  n_docs_memory -->|3| n_brain
  n_docs_memory -->|3| n_extensions
  n_expenses -.->|3| n_reports
  n_hr -.->|3| n_assets
  n_hr -.->|3| n_data_io
  n_hr -.->|3| n_pos
  n_http_edge -.->|3| n_crm
  n_logistics -.->|3| n_crm
  n_logistics -.->|3| n_security_program
  n_manufacturing -->|3| n_data_io
  n_mixed_handlers -.->|3| n_connectors
  n_mixed_handlers -.->|3| n_expenses
  n_oms -.->|3| n_assets
  n_oms -.->|3| n_printing
  n_ops_tooling -.->|3| n_reports
  n_outbox -.->|3| n_connectors
  n_pos -->|3| n_security_program
  n_printing -.->|3| n_approval
  n_printing -.->|3| n_data_io
  n_printing -.->|3| n_logistics
  n_procurement -.->|3| n_docs_memory
  n_procurement -.->|3| n_expenses
  n_procurement -.->|3| n_mixed_handlers
  n_procurement -.->|3| n_ui_shell
  n_reports -.->|3| n_assets
  n_reports -.->|3| n_http_edge
  n_security_program -.->|3| n_connectors
  n_security_program -.->|3| n_doc_kernel
  n_security_program -.->|3| n_pos
  n_store_app -.->|3| n_extensions
  n_store_app -.->|3| n_printing
  n_store_app -.->|3| n_ui_shell
  n_tax -.->|3| n_assets
  n_tax -.->|3| n_http_edge
  n_tax -.->|3| n_pim
  n_tenancy -.->|3| n_approval
  n_tenancy -.->|3| n_data_io
  n_tenancy -.->|3| n_docs_memory
  n_tenancy -.->|3| n_wms
  n_wms -.->|3| n_connectors
  n_wms -->|3| n_manufacturing
  n_ui_shell ==>|HTTP/JSON| n_http_edge
  n_ui_offline ==>|queued replay| n_http_edge
  n_industry_profiles ==>|loaded at runtime| n_doc_kernel
  n_connectors ==>|drains the queue| n_outbox
  n_ops_tooling ==>|builds & restarts| n_http_edge
  n_brain ==>|keeps in sync| n_docs_memory
  classDef n_cortex stroke:#2a78d6,stroke-width:2px;
  class n_ui_shell,n_ui_offline,n_store_app,n_industry_profiles n_cortex;
  classDef n_brainstem stroke:#eb6834,stroke-width:2px;
  class n_http_edge,n_doc_kernel,n_identity,n_tenancy,n_approval,n_mixed_handlers,n_security_program n_brainstem;
  classDef n_business stroke:#1baf7a,stroke-width:2px;
  class n_finance,n_tax,n_procurement,n_inventory,n_wms,n_oms,n_pos,n_pim,n_crm,n_hr,n_manufacturing,n_assets,n_expenses,n_reports,n_logistics,n_data_io n_business;
  classDef n_peripheral stroke:#eda100,stroke-width:2px;
  class n_connectors,n_printing,n_extensions n_peripheral;
  classDef n_autonomic stroke:#e87ba4,stroke-width:2px;
  class n_outbox n_autonomic;
  classDef n_memory stroke:#008300,stroke-width:2px;
  class n_docs_memory,n_brain n_memory;
  classDef n_motor stroke:#4a3aa7,stroke-width:2px;
  class n_ops_tooling n_motor;
```

*Showing every non-hub connection of weight 3 or more (464 of them).*

### 2c. Declared connections

These are asserted in `brain.map.json`, not measured. Each one is a boundary a call-graph extractor cannot cross.

| From | To | Boundary | Why it has to be declared |
|---|---|---|---|
| SPA Shell | HTTP Edge & Middleware | HTTP/JSON | The SPA is JavaScript and the server is Go. apiFetch() calls the route table over the network; no extractor can link the two. |
| Error & Message Catalog | SPA Shell | error envelope | showApiError() renders the exact code/message the catalog returns. Contract enforced by convention on both sides, invisible to either language's AST. |
| Offline Store & Device I/O | HTTP Edge & Middleware | queued replay | Offline POS writes queue into IndexedDB and are replayed against the same endpoints when the network returns. |
| Industry Profiles | Document Kernel | loaded at runtime | SwitchIndustryProfile reads a JSON profile off disk by path; the profiles are data, not code, so nothing links to them statically. |
| Channel Connectors | Event Outbox & Async Job Runner | drains the queue | The outbox worker dispatches by event name through a registry rather than by direct call, so the edge is a table lookup, not a call site. |
| Build, Deploy & Operate | Persistence & Migrations | applies migrations | promote.ps1 and deploy/migrate.sh run the migration files; PowerShell and .sql are both outside the Go call graph. |
| Build, Deploy & Operate | HTTP Edge & Middleware | builds & restarts | manage.ps1/promote.ps1 build the binary and control its lifecycle from outside the process entirely. |
| The Brain Map (this) | Project Documentation | keeps in sync | The brain is regenerated alongside the big 3 docs; the relationship is a convention in CLAUDE.md, not a code dependency. |

## 3. Signal pathways

The routes a signal actually takes through the brain. These are described by hand in `brain.map.json` (`pathways`) because ordering is intent — a call graph can tell you that A reaches B, not that it must happen third.

### Request signal path

What happens to one API call, in order. Everything downstream of apiMiddleware trusts the Resolved-* headers it sets and nothing the client claimed.

```mermaid
flowchart LR
  n_request0["Browser: apiFetch()<br/><small>public/app.js</small>"]
  n_request1["Route table<br/><small>internal/server/routes.go</small>"]
  n_request0 --> n_request1
  n_request2["apiMiddleware: CORS → 2MB cap → rate limit → panic recovery<br/><small>internal/server/middleware.go</small>"]
  n_request1 --> n_request2
  n_request3["JWT verify → tenant resolve → Resolved-Tenant-ID / Resolved-User-ID headers<br/><small>internal/server/middleware.go</small>"]
  n_request2 --> n_request3
  n_request4["handler<br/><small>internal/server/handlers_*.go</small>"]
  n_request3 --> n_request4
  n_request5["engine<br/><small>engines/*.go</small>"]
  n_request4 --> n_request5
  n_request6["GetTenantSchema + SetSearchPath<br/><small>db/db.go</small>"]
  n_request5 --> n_request6
  n_request7["PostgreSQL tenant schema<br/><small>db/migrations/migration.sql</small>"]
  n_request6 --> n_request7
  n_request8["writeAPIError / JSON envelope<br/><small>internal/server/apierror.go</small>"]
  n_request7 --> n_request8
  n_request9["showApiError()<br/><small>public/app.js</small>"]
  n_request8 --> n_request9
```

### Outbound integration path

No user-facing transaction ever makes a synchronous outbound HTTP call. This is why a down Shopify cannot hang a checkout.

```mermaid
flowchart LR
  n_outbox0["business write (same DB tx)<br/><small>engines/pos_checkout.go</small>"]
  n_outbox1["PublishEvent(tx, …)<br/><small>engines/outbox.go</small>"]
  n_outbox0 --> n_outbox1
  n_outbox2["integration_event_outbox row<br/><small>db/migrations/migration.sql</small>"]
  n_outbox1 --> n_outbox2
  n_outbox3["StartOutboxWorker poller<br/><small>engines/outbox.go</small>"]
  n_outbox2 --> n_outbox3
  n_outbox4["connector client<br/><small>engines/connector_shopify.go</small>"]
  n_outbox3 --> n_outbox4
  n_outbox5["external platform"]
  n_outbox4 --> n_outbox5
```

### Maker-checker path

Any approval-gated document follows this. Editing an already-approved document resets it to pending rather than silently keeping the approval.

```mermaid
flowchart LR
  n_approval0["document submitted<br/><small>internal/server/handlers_core_doc_engine.go</small>"]
  n_approval1["ValidateDocument<br/><small>engines/doctype.go</small>"]
  n_approval0 --> n_approval1
  n_approval2["IsApprovalGated / RequiredApproverRoleForAmount<br/><small>engines/approval.go</small>"]
  n_approval1 --> n_approval2
  n_approval3["SubmitForApproval → Pending<br/><small>engines/approval.go</small>"]
  n_approval2 --> n_approval3
  n_approval4["DecideApproval (different user, required role)<br/><small>engines/approval.go</small>"]
  n_approval3 --> n_approval4
  n_approval5["status transition<br/><small>engines/status_transition.go</small>"]
  n_approval4 --> n_approval5
  n_approval6["GL posting<br/><small>engines/finance.go</small>"]
  n_approval5 --> n_approval6
  n_approval7["audit log<br/><small>engines/logs.go</small>"]
  n_approval6 --> n_approval7
```

### Boot & reflex startup

What comes up when the binary starts, before it ever serves a request. One cancellable context is threaded into every worker so SIGTERM lets them finish a tick and exit.

```mermaid
flowchart LR
  n_boot0["cmd/server/main.go<br/><small>cmd/server/main.go</small>"]
  n_boot1["server.Run()<br/><small>internal/server/routes.go</small>"]
  n_boot0 --> n_boot1
  n_boot2["InitDB + pending-migration warning<br/><small>db/migrate.go</small>"]
  n_boot1 --> n_boot2
  n_boot3["UTF8 + seed-admin refusal checks<br/><small>db/db.go</small>"]
  n_boot2 --> n_boot3
  n_boot4["background workers: outbox, PIM publish, Magento poll, patch intake, ops alerts, integrations, report export, scheduled reports, recurring journals, loyalty expiry, campaigns<br/><small>internal/server/routes.go</small>"]
  n_boot3 --> n_boot4
  n_boot5["route registration → ListenAndServe<br/><small>internal/server/routes.go</small>"]
  n_boot4 --> n_boot5
```

## 4. Region index

| Region | Lobe | Files | Symbols | Busiest connection |
|---|---|---:|---:|---|
| [SPA Shell](#spa-shell) | Cortex — Interface | 229 | 4061 | → Tenancy, Packaging & Settings (54) |
| [Offline Store & Device I/O](#offline-store--device-io) | Cortex — Interface | 1 | 2 | — |
| [Store App (PWA)](#store-app-pwa) | Cortex — Interface | 24 | 244 | → Error & Message Catalog (25) |
| [Industry Profiles](#industry-profiles) | Cortex — Interface | 10 | 0 | — |
| [HTTP Edge & Middleware](#http-edge--middleware) | Brainstem — Kernel | 17 | 154 | → Identity, RBAC & MFA (21) |
| [Error & Message Catalog](#error--message-catalog) | Brainstem — Kernel | 7 | 34 | ← Inventory & Planning (148) |
| [Document Kernel](#document-kernel) | Brainstem — Kernel | 47 | 478 | ← Procurement & Vendors (316) |
| [Identity, RBAC & MFA](#identity-rbac--mfa) | Brainstem — Kernel | 57 | 585 | → Persistence & Migrations (93) |
| [Tenancy, Packaging & Settings](#tenancy-packaging--settings) | Brainstem — Kernel | 102 | 1233 | ← CRM & Loyalty (90) |
| [Approval Engine (maker-checker)](#approval-engine-maker-checker) | Brainstem — Kernel | 13 | 126 | ← Inventory & Planning (29) |
| [Persistence & Migrations](#persistence--migrations) | Brainstem — Kernel | 582 | 60 | ← Product Information (PIM) (210) |
| [Cross-module API Handlers](#cross-module-api-handlers) | Brainstem — Kernel | 4 | 131 | → Error & Message Catalog (120) |
| [Finance & General Ledger](#finance--general-ledger) | Functional Lobes — Business Operations | 98 | 1245 | → Persistence & Migrations (209) |
| [Tax & Statutory](#tax--statutory) | Functional Lobes — Business Operations | 25 | 425 | ← Procurement & Vendors (129) |
| [Procurement & Vendors](#procurement--vendors) | Functional Lobes — Business Operations | 81 | 1181 | → Document Kernel (316) |
| [Inventory & Planning](#inventory--planning) | Functional Lobes — Business Operations | 92 | 1190 | → Procurement & Vendors (173) |
| [Warehouse Management (WMS)](#warehouse-management-wms) | Functional Lobes — Business Operations | 70 | 715 | → Persistence & Migrations (210) |
| [Orders & Fulfillment (OMS)](#orders--fulfillment-oms) | Functional Lobes — Business Operations | 63 | 633 | → Document Kernel (123) |
| [Point of Sale](#point-of-sale) | Functional Lobes — Business Operations | 75 | 818 | → Finance & General Ledger (198) |
| [Product Information (PIM)](#product-information-pim) | Functional Lobes — Business Operations | 107 | 1279 | → Persistence & Migrations (210) |
| [CRM & Loyalty](#crm--loyalty) | Functional Lobes — Business Operations | 74 | 944 | → Document Kernel (129) |
| [HR & Payroll](#hr--payroll) | Functional Lobes — Business Operations | 24 | 209 | → Persistence & Migrations (49) |
| [Manufacturing & MRP](#manufacturing--mrp) | Functional Lobes — Business Operations | 9 | 133 | → Finance & General Ledger (34) |
| [Fixed Assets, Service & Quality Management](#fixed-assets-service--quality-management) | Functional Lobes — Business Operations | 40 | 479 | → Procurement & Vendors (107) |
| [Expense Management](#expense-management) | Functional Lobes — Business Operations | 10 | 86 | → Error & Message Catalog (19) |
| [Reporting Engine](#reporting-engine) | Functional Lobes — Business Operations | 63 | 977 | → Persistence & Migrations (79) |
| [Shipping & Logistics](#shipping--logistics) | Functional Lobes — Business Operations | 9 | 171 | → Channel Connectors (35) |
| [Bulk Data I/O](#bulk-data-io) | Functional Lobes — Business Operations | 46 | 747 | → Document Kernel (107) |
| [Channel Connectors](#channel-connectors) | Peripheral Nerves — Integrations | 45 | 741 | → Error & Message Catalog (91) |
| [Device Printing (PrintBridge)](#device-printing-printbridge) | Peripheral Nerves — Integrations | 42 | 871 | → Procurement & Vendors (79) |
| [Extension Platform](#extension-platform) | Peripheral Nerves — Integrations | 47 | 802 | → Error & Message Catalog (97) |
| [Event Outbox & Async Job Runner](#event-outbox--async-job-runner) | Autonomic — Background & Reflexes | 23 | 410 | ← Product Information (PIM) (115) |
| [Logging, Alerting & Notifications](#logging-alerting--notifications) | Autonomic — Background & Reflexes | 22 | 282 | ← Finance & General Ledger (100) |
| [Project Documentation](#project-documentation) | Hippocampus — Written Memory | 602 | 7220 | ← The Brain Map (this) (350) |
| [The Brain Map (this)](#the-brain-map-this) | Hippocampus — Written Memory | 7 | 120 | → Project Documentation (350) |
| [Build, Deploy & Operate](#build-deploy--operate) | Motor Cortex — Build & Delivery | 93 | 496 | → Identity, RBAC & MFA (16) |
| [Security Baseline & Attack Surface](#security-baseline--attack-surface) | Brainstem — Kernel | 59 | 525 | → Logging, Alerting & Notifications (60) |
| [Test Suite](#test-suite) | Cerebellum — Verification | 1268 | 6203 | — |

## 5. Region detail

### Cortex — Interface

*What the user sees and touches. Every business intent enters here.*

#### SPA Shell

The whole frontend: one hand-written vanilla-JS single-page app, no framework and no build step. Owns routing (renderView), every screen's markup, the two dialog systems, and the shared apiFetch/showApiError error path.

**Most connected symbols**

- `label()` — [public/view-guide.js](../../public/view-guide.js#L21) · degree 72
- `apiFetch()` — [public/app.js](../../public/app.js#L1519) · degree 32
- `renderPOComposer()` — [public/view-procurement.js](../../public/view-procurement.js#L913) · degree 30
- `start()` — [public/view-guide.js](../../public/view-guide.js#L641) · degree 30
- `renderShip()` — [public/view-oms-steps.js](../../public/view-oms-steps.js#L1031) · degree 28
- `url()` — [public/view-asset-count.js](../../public/view-asset-count.js#L10) · degree 28

**Wired to**

- → **Tenancy, Packaging & Settings** — 54 relationships, 54 inferred
- → **Device Printing (PrintBridge)** — 27 relationships, 27 inferred
- → **Identity, RBAC & MFA** — 24 relationships, 21 inferred
- → **Document Kernel** — 10 relationships, 10 inferred
- → **Persistence & Migrations** — 9 relationships, 9 inferred
- → **Error & Message Catalog** — 8 relationships, 8 inferred
- → **Finance & General Ledger** — 6 relationships, 6 inferred
- → **Approval Engine (maker-checker)** — 5 relationships, 5 inferred
- ← **Device Printing (PrintBridge)** — 24 relationships, 24 inferred
- ← **Procurement & Vendors** — 3 relationships, 3 inferred
- ← **Store App (PWA)** — 3 relationships, 3 inferred
- ← **Document Kernel** — 2 relationships, 2 inferred
- ← **Approval Engine (maker-checker)** — 1 relationship, 1 inferred
- ← **Extension Platform** — 1 relationship, 1 inferred
- ← **Identity, RBAC & MFA** — 1 relationship, 1 inferred
- ← **Tenancy, Packaging & Settings** — 1 relationship, 1 inferred

<details><summary>229 files</summary>

- [engines/guide_learning.go](../../engines/guide_learning.go)
- [engines/guide_reasons.go](../../engines/guide_reasons.go)
- [engines/guide_reports.go](../../engines/guide_reports.go)
- [engines/guide_tours.go](../../engines/guide_tours.go)
- [engines/guide_tours.json](../../engines/guide_tours.json)
- [engines/guide_words.go](../../engines/guide_words.go)
- [internal/server/handlers_guide.go](../../internal/server/handlers_guide.go)
- [public/app.js](../../public/app.js)
- [public/brand-logo-dark.png](../../public/brand-logo-dark.png)
- [public/brand-logo.png](../../public/brand-logo.png)
- [public/brand-mark.png](../../public/brand-mark.png)
- [public/caret-list.js](../../public/caret-list.js)
- [public/components/erp-typeahead.js](../../public/components/erp-typeahead.js)
- [public/config.css](../../public/config.css)
- [public/failed-reads.js](../../public/failed-reads.js)
- [public/favicon-16.png](../../public/favicon-16.png)
- [public/favicon.png](../../public/favicon.png)
- [public/favicon.svg](../../public/favicon.svg)
- [public/formula-box.css](../../public/formula-box.css)
- [public/formula-box.js](../../public/formula-box.js)
- [public/formula-box.test.mjs](../../public/formula-box.test.mjs)
- [public/guide-act.js](../../public/guide-act.js)
- [public/guide-answer.js](../../public/guide-answer.js)
- [public/guide-assist.js](../../public/guide-assist.js)
- [public/guide-atlas.json](../../public/guide-atlas.json)
- [public/guide-box.js](../../public/guide-box.js)
- [public/guide-called.json](../../public/guide-called.json)
- [public/guide-context.js](../../public/guide-context.js)
- [public/guide-jobs.js](../../public/guide-jobs.js)
- [public/guide-know.js](../../public/guide-know.js)
- [public/guide-panel.js](../../public/guide-panel.js)
- [public/guide-read.js](../../public/guide-read.js)
- [public/guide-read.test.mjs](../../public/guide-read.test.mjs)
- [public/guide-spell.js](../../public/guide-spell.js)
- [public/guide-steps.js](../../public/guide-steps.js)
- [public/guide-steps.test.mjs](../../public/guide-steps.test.mjs)
- [public/guide-type.js](../../public/guide-type.js)
- [public/guide-type.test.mjs](../../public/guide-type.test.mjs)
- [public/guide-why.js](../../public/guide-why.js)
- [public/image-viewer.css](../../public/image-viewer.css)
- [public/image-viewer.js](../../public/image-viewer.js)
- [public/index.html](../../public/index.html)
- [public/inventory.css](../../public/inventory.css)
- [public/kb.css](../../public/kb.css)
- [public/line-upload.test.mjs](../../public/line-upload.test.mjs)
- [public/list-columns.js](../../public/list-columns.js)
- [public/one-press.js](../../public/one-press.js)
- [public/photo-lighten.js](../../public/photo-lighten.js)
- [public/photo-lighten.test.mjs](../../public/photo-lighten.test.mjs)
- [public/pin-directory.json](../../public/pin-directory.json)
- [public/pos-bill-summary.js](../../public/pos-bill-summary.js)
- [public/pos-bill-summary.test.mjs](../../public/pos-bill-summary.test.mjs)
- [public/refused-lookups.test.mjs](../../public/refused-lookups.test.mjs)
- [public/rf.css](../../public/rf.css)
- [public/row-actions.js](../../public/row-actions.js)
- [public/shell-identity.js](../../public/shell-identity.js)
- [public/shell-nav.js](../../public/shell-nav.js)
- [public/shell-quick.js](../../public/shell-quick.js)
- [public/shell-steady.css](../../public/shell-steady.css)
- [public/shell-steady.js](../../public/shell-steady.js)
- [public/shortcut-codes.json](../../public/shortcut-codes.json)
- [public/shortcuts.css](../../public/shortcuts.css)
- [public/shortcuts.js](../../public/shortcuts.js)
- [public/shortcuts.test.mjs](../../public/shortcuts.test.mjs)
- [public/store.css](../../public/store.css)
- [public/styles.css](../../public/styles.css)
- [public/task-progress.js](../../public/task-progress.js)
- [public/task-progress.test.mjs](../../public/task-progress.test.mjs)
- [public/theme-boot.js](../../public/theme-boot.js)
- [public/txn-screen.css](../../public/txn-screen.css)
- [public/txn-screen.js](../../public/txn-screen.js)
- [public/view-addons.js](../../public/view-addons.js)
- [public/view-admin.js](../../public/view-admin.js)
- [public/view-ai-access.js](../../public/view-ai-access.js)
- [public/view-ai-drafts.js](../../public/view-ai-drafts.js)
- [public/view-api-access-detail.js](../../public/view-api-access-detail.js)
- [public/view-api-access-grid.js](../../public/view-api-access-grid.js)
- [public/view-api-access.js](../../public/view-api-access.js)
- [public/view-ask-words.js](../../public/view-ask-words.js)
- [public/view-asset-count.js](../../public/view-asset-count.js)
- [public/view-asset-extras.js](../../public/view-asset-extras.js)
- [public/view-asset-tags.js](../../public/view-asset-tags.js)
- [public/view-assets.js](../../public/view-assets.js)
- [public/view-attribute-library.js](../../public/view-attribute-library.js)
- [public/view-b2b-pricing.js](../../public/view-b2b-pricing.js)
- [public/view-bank-files.js](../../public/view-bank-files.js)
- [public/view-bin-tools.js](../../public/view-bin-tools.js)
- [public/view-branding.js](../../public/view-branding.js)
- [public/view-bulk-purchase.js](../../public/view-bulk-purchase.js)
- [public/view-bulk-sales.js](../../public/view-bulk-sales.js)
- [public/view-channel-files.js](../../public/view-channel-files.js)
- [public/view-channel-listings.js](../../public/view-channel-listings.js)
- [public/view-cities.js](../../public/view-cities.js)
- [public/view-client-billing.js](../../public/view-client-billing.js)
- [public/view-company-buying.js](../../public/view-company-buying.js)
- [public/view-consumption.js](../../public/view-consumption.js)
- [public/view-control-panel.js](../../public/view-control-panel.js)
- [public/view-crm-messaging.js](../../public/view-crm-messaging.js)
- [public/view-crm-meta.js](../../public/view-crm-meta.js)
- [public/view-crm-sales.js](../../public/view-crm-sales.js)
- [public/view-crm-service.js](../../public/view-crm-service.js)
- [public/view-crm.js](../../public/view-crm.js)
- [public/view-custom-orders.js](../../public/view-custom-orders.js)
- [public/view-dashboards.js](../../public/view-dashboards.js)
- [public/view-data-governance.js](../../public/view-data-governance.js)
- [public/view-data-healer.js](../../public/view-data-healer.js)
- [public/view-data-quality.js](../../public/view-data-quality.js)
- [public/view-day-end.js](../../public/view-day-end.js)
- [public/view-document-links.js](../../public/view-document-links.js)
- [public/view-documents.js](../../public/view-documents.js)
- [public/view-einvoice.js](../../public/view-einvoice.js)
- [public/view-ewaybill.js](../../public/view-ewaybill.js)
- [public/view-expense-bill.js](../../public/view-expense-bill.js)
- [public/view-expenses.js](../../public/view-expenses.js)
- [public/view-finance-coa.js](../../public/view-finance-coa.js)
- [public/view-finance.js](../../public/view-finance.js)
- [public/view-gate-entry.js](../../public/view-gate-entry.js)
- [public/view-golive.js](../../public/view-golive.js)
- [public/view-gstr-files.js](../../public/view-gstr-files.js)
- [public/view-gstr1-lock.js](../../public/view-gstr1-lock.js)
- [public/view-guide.css](../../public/view-guide.css)
- [public/view-guide.js](../../public/view-guide.js)
- [public/view-handoff.js](../../public/view-handoff.js)
- [public/view-help-steps.js](../../public/view-help-steps.js)
- [public/view-help.js](../../public/view-help.js)
- [public/view-home-approvals.js](../../public/view-home-approvals.js)
- [public/view-hr-day.js](../../public/view-hr-day.js)
- [public/view-hr-pay-extras.js](../../public/view-hr-pay-extras.js)
- [public/view-hr-people.js](../../public/view-hr-people.js)
- [public/view-hr.js](../../public/view-hr.js)
- [public/view-images.js](../../public/view-images.js)
- [public/view-import-jobs.js](../../public/view-import-jobs.js)
- [public/view-import-modal.js](../../public/view-import-modal.js)
- [public/view-import-staging.js](../../public/view-import-staging.js)
- [public/view-inbox.js](../../public/view-inbox.js)
- [public/view-inline.css](../../public/view-inline.css)
- [public/view-integration-credentials.js](../../public/view-integration-credentials.js)
- [public/view-inventory-erp.js](../../public/view-inventory-erp.js)
- [public/view-inventory-planning.js](../../public/view-inventory-planning.js)
- [public/view-item-form.js](../../public/view-item-form.js)
- [public/view-jobwork.js](../../public/view-jobwork.js)
- [public/view-journal-tools.js](../../public/view-journal-tools.js)
- [public/view-journal.js](../../public/view-journal.js)
- [public/view-loyalty.js](../../public/view-loyalty.js)
- [public/view-manufacturing-confirmations.js](../../public/view-manufacturing-confirmations.js)
- [public/view-manufacturing.js](../../public/view-manufacturing.js)
- [public/view-market-harvest.js](../../public/view-market-harvest.js)
- [public/view-master-recode.js](../../public/view-master-recode.js)
- [public/view-migration-history.js](../../public/view-migration-history.js)
- [public/view-migration.js](../../public/view-migration.js)
- [public/view-offer-form.js](../../public/view-offer-form.js)
- [public/view-offline-sales.js](../../public/view-offline-sales.js)
- [public/view-oms-channels.js](../../public/view-oms-channels.js)
- [public/view-oms-freight.js](../../public/view-oms-freight.js)
- [public/view-oms-steps.js](../../public/view-oms-steps.js)
- [public/view-oms.js](../../public/view-oms.js)
- [public/view-pickers.js](../../public/view-pickers.js)
- [public/view-piece-correction.js](../../public/view-piece-correction.js)
- [public/view-piece-hold.js](../../public/view-piece-hold.js)
- [public/view-pim-ai-photos.js](../../public/view-pim-ai-photos.js)
- [public/view-pim-category-rules.js](../../public/view-pim-category-rules.js)
- [public/view-pim-channels.js](../../public/view-pim-channels.js)
- [public/view-pim-data.js](../../public/view-pim-data.js)
- [public/view-pim-extras.js](../../public/view-pim-extras.js)
- [public/view-pim-products.js](../../public/view-pim-products.js)
- [public/view-pim-property-map.js](../../public/view-pim-property-map.js)
- [public/view-pim-range.js](../../public/view-pim-range.js)
- [public/view-pim-stewardship.js](../../public/view-pim-stewardship.js)
- [public/view-pim-templates.css](../../public/view-pim-templates.css)
- [public/view-pim-templates.js](../../public/view-pim-templates.js)
- [public/view-pim-value-rules.css](../../public/view-pim-value-rules.css)
- [public/view-pim-value-rules.js](../../public/view-pim-value-rules.js)
- [public/view-pim.js](../../public/view-pim.js)
- [public/view-planning.js](../../public/view-planning.js)
- [public/view-pos-bulk-bills.js](../../public/view-pos-bulk-bills.js)
- [public/view-pos-bulk-bills.test.mjs](../../public/view-pos-bulk-bills.test.mjs)
- [public/view-pos-customer.js](../../public/view-pos-customer.js)
- [public/view-pos-extras.js](../../public/view-pos-extras.js)
- [public/view-pos.js](../../public/view-pos.js)
- [public/view-printing.js](../../public/view-printing.js)
- [public/view-privacy-requests.js](../../public/view-privacy-requests.js)
- [public/view-procurement.js](../../public/view-procurement.js)
- [public/view-product-sheet.js](../../public/view-product-sheet.js)
- [public/view-profile.js](../../public/view-profile.js)
- [public/view-progress.js](../../public/view-progress.js)
- [public/view-purchase-contracts.js](../../public/view-purchase-contracts.js)
- [public/view-purchase-trust.js](../../public/view-purchase-trust.js)
- [public/view-quality-fill.js](../../public/view-quality-fill.js)
- [public/view-quality-scar.js](../../public/view-quality-scar.js)
- [public/view-quality.js](../../public/view-quality.js)
- [public/view-receipt.js](../../public/view-receipt.js)
- [public/view-reorder.js](../../public/view-reorder.js)
- [public/view-reports.js](../../public/view-reports.js)
- [public/view-reprint.js](../../public/view-reprint.js)
- [public/view-returns.js](../../public/view-returns.js)
- [public/view-rf-traceability.js](../../public/view-rf-traceability.js)
- [public/view-rfq.js](../../public/view-rfq.js)
- [public/view-roles.js](../../public/view-roles.js)
- [public/view-sales-history.js](../../public/view-sales-history.js)
- [public/view-sales-invoice.js](../../public/view-sales-invoice.js)
- [public/view-security-notify.js](../../public/view-security-notify.js)
- [public/view-security.js](../../public/view-security.js)
- [public/view-service-desk.js](../../public/view-service-desk.js)
- [public/view-service-entry.js](../../public/view-service-entry.js)
- [public/view-set-off.js](../../public/view-set-off.js)
- [public/view-setup-workbook.js](../../public/view-setup-workbook.js)
- [public/view-shopify.js](../../public/view-shopify.js)
- [public/view-stock-age.js](../../public/view-stock-age.js)
- [public/view-stock-locations.js](../../public/view-stock-locations.js)
- [public/view-stock-requests.js](../../public/view-stock-requests.js)
- [public/view-store.js](../../public/view-store.js)
- [public/view-stores.js](../../public/view-stores.js)
- [public/view-subscription.js](../../public/view-subscription.js)
- [public/view-supplier-portal.js](../../public/view-supplier-portal.js)
- [public/view-tally-opening.js](../../public/view-tally-opening.js)
- [public/view-tds-returns.js](../../public/view-tds-returns.js)
- [public/view-transfer-allocation.js](../../public/view-transfer-allocation.js)
- [public/view-transfers.js](../../public/view-transfers.js)
- [public/view-users.js](../../public/view-users.js)
- [public/view-vendor-advance.js](../../public/view-vendor-advance.js)
- [public/view-vendor-bill-receipts.js](../../public/view-vendor-bill-receipts.js)
- [public/view-vendor-link.js](../../public/view-vendor-link.js)
- [public/view-vendor-onboarding.js](../../public/view-vendor-onboarding.js)
- [public/view-warehouse.js](../../public/view-warehouse.js)
- [public/view-wholesale.js](../../public/view-wholesale.js)
- [public/view-wms-all.js](../../public/view-wms-all.js)
- [public/view-wms-labour.js](../../public/view-wms-labour.js)
- [public/view-workflows.css](../../public/view-workflows.css)
- [public/view-workflows.js](../../public/view-workflows.js)

</details>

#### Offline Store & Device I/O

Browser-side IndexedDB queue that lets POS keep selling when the network drops, plus on-device barcode/QR rendering.

**Most connected symbols**

- `INITIAL_ERP_DATA` — [public/db.js](../../public/db.js#L3) · degree 0

**Wired to**

- → **HTTP Edge & Middleware** — declared: queued replay

<details><summary>1 file</summary>

- [public/db.js](../../public/db.js)

</details>

#### Store App (PWA)

Installable phone app for store staff at /store/ (Stage 102): ERP sign-in or a PIN on a registered store phone, working store, approvals, scan-an-item, Today, receive / count / labels by scanning, basket to the till, order from another store, push alerts (Web Push, VAPID), and the CRM tiles Serve a customer and My tasks (Stage 101).

**Most connected symbols**

- `api()` — [public/store/store.js](../../public/store/store.js#L110) · degree 23
- `storeAppJSON()` — [internal/server/handlers_store_app_more.go](../../internal/server/handlers_store_app_more.go#L26) · degree 23
- `storeAppCaller()` — [internal/server/handlers_store_app_more.go](../../internal/server/handlers_store_app_more.go#L21) · degree 20
- `StoreAppCreateOrder()` — [engines/store_app_floor.go](../../engines/store_app_floor.go#L61) · degree 16
- `StoreAppLookup()` — [engines/store_app.go](../../engines/store_app.go#L63) · degree 15
- `StoreAppReceiveDocument()` — [engines/store_app_stock.go](../../engines/store_app_stock.go#L253) · degree 15

**Wired to**

- → **Error & Message Catalog** — 25 relationships, 25 inferred
- → **Persistence & Migrations** — 25 relationships, 25 inferred
- → **Identity, RBAC & MFA** — 20 relationships, 18 inferred
- → **Logging, Alerting & Notifications** — 17 relationships, 17 inferred
- → **Procurement & Vendors** — 17 relationships, 17 inferred
- → **Warehouse Management (WMS)** — 11 relationships, 10 inferred
- → **Tenancy, Packaging & Settings** — 10 relationships, 10 inferred
- → **Inventory & Planning** — 9 relationships, 9 inferred
- ← **Fixed Assets, Service & Quality Management** — 14 relationships, 14 inferred
- ← **SPA Shell** — 4 relationships, 4 inferred
- ← **HTTP Edge & Middleware** — 2 relationships, 2 inferred
- ← **CRM & Loyalty** — 1 relationship, 1 inferred
- ← **Expense Management** — 1 relationship, 1 inferred
- ← **Identity, RBAC & MFA** — 1 relationship, 1 inferred
- ← **Inventory & Planning** — 1 relationship, 1 inferred

<details><summary>24 files</summary>

- [engines/store_app.go](../../engines/store_app.go)
- [engines/store_app_devices.go](../../engines/store_app_devices.go)
- [engines/store_app_floor.go](../../engines/store_app_floor.go)
- [engines/store_app_stock.go](../../engines/store_app_stock.go)
- [engines/store_app_today.go](../../engines/store_app_today.go)
- [engines/web_push.go](../../engines/web_push.go)
- [internal/server/handlers_store_app.go](../../internal/server/handlers_store_app.go)
- [internal/server/handlers_store_app_more.go](../../internal/server/handlers_store_app_more.go)
- [public/store/apple-touch-icon.png](../../public/store/apple-touch-icon.png)
- [public/store/icon-192.png](../../public/store/icon-192.png)
- [public/store/icon-512.png](../../public/store/icon-512.png)
- [public/store/icon-maskable-512.png](../../public/store/icon-maskable-512.png)
- [public/store/icon.svg](../../public/store/icon.svg)
- [public/store/index.html](../../public/store/index.html)
- [public/store/manifest.json](../../public/store/manifest.json)
- [public/store/store-crm.js](../../public/store/store-crm.js)
- [public/store/store-earnings.js](../../public/store/store-earnings.js)
- [public/store/store-floor.js](../../public/store/store-floor.js)
- [public/store/store-inspect.js](../../public/store/store-inspect.js)
- [public/store/store-stock.js](../../public/store/store-stock.js)
- [public/store/store-today.js](../../public/store/store-today.js)
- [public/store/store.css](../../public/store/store.css)
- [public/store/store.js](../../public/store/store.js)
- [public/store/sw.js](../../public/store/sw.js)

</details>

#### Industry Profiles

Per-vertical master-data and field packs (jewellery, pharma, food & bev, auto, …) loaded by SwitchIndustryProfile to reshape the same kernel into a different industry.

**Wired to**

- → **Document Kernel** — declared: loaded at runtime

<details><summary>10 files</summary>

- [public/profiles/agriculture.json](../../public/profiles/agriculture.json)
- [public/profiles/auto.json](../../public/profiles/auto.json)
- [public/profiles/clothing.json](../../public/profiles/clothing.json)
- [public/profiles/construction.json](../../public/profiles/construction.json)
- [public/profiles/food_bev.json](../../public/profiles/food_bev.json)
- [public/profiles/jewelry.json](../../public/profiles/jewelry.json)
- [public/profiles/medical.json](../../public/profiles/medical.json)
- [public/profiles/metal.json](../../public/profiles/metal.json)
- [public/profiles/pharma.json](../../public/profiles/pharma.json)
- [public/profiles/semiconductor.json](../../public/profiles/semiconductor.json)

</details>

### Brainstem — Kernel

*Involuntary and non-negotiable. Every single request passes through here, whatever it is asking for.*

#### HTTP Edge & Middleware

The one door in. apiMiddleware does CORS allowlist, route-aware request envelope limits and deadlines, per-category rate limiting, panic recovery, JWT verification and tenant resolution, then publishes Resolved-* headers every handler downstream reads. routes.go is the full route table and the background-worker startup list. tenant_host.go maps <slug>.<TENANT_BASE_DOMAIN> to a tenant and gates Caddy's on-demand certificate issuance.

**Most connected symbols**

- `apiMiddleware()` — [internal/server/middleware.go](../../internal/server/middleware.go#L1247) · degree 212
- `Run()` — [internal/server/routes.go](../../internal/server/routes.go#L26) · degree 76
- `.Stat()` — [internal/webasset/served_files.go](../../internal/webasset/served_files.go#L93) · degree 64
- `decodeOptionalBody()` — [internal/server/request_envelope.go](../../internal/server/request_envelope.go#L525) · degree 37
- `registerRoutes()` — [internal/server/routes.go](../../internal/server/routes.go#L323) · degree 33
- `attachmentDisposition()` — [internal/server/attachment_disposition.go](../../internal/server/attachment_disposition.go#L13) · degree 28

**Wired to**

- → **Identity, RBAC & MFA** — 21 relationships, 21 inferred
- → **Tenancy, Packaging & Settings** — 20 relationships, 20 inferred
- → **Event Outbox & Async Job Runner** — 19 relationships, 18 inferred
- → **Error & Message Catalog** — 17 relationships, 17 inferred
- → **Extension Platform** — 16 relationships, 16 inferred
- → **Security Baseline & Attack Surface** — 15 relationships, 15 inferred
- → **Finance & General Ledger** — 12 relationships, 12 inferred
- → **Logging, Alerting & Notifications** — 12 relationships, 12 inferred
- ← **Extension Platform** — 17 relationships, 17 inferred
- ← **Tenancy, Packaging & Settings** — 16 relationships, 16 inferred
- ← **Channel Connectors** — 12 relationships, 12 inferred
- ← **Product Information (PIM)** — 10 relationships, 10 inferred
- ← **Cross-module API Handlers** — 9 relationships, 9 inferred
- ← **Procurement & Vendors** — 9 relationships, 9 inferred
- ← **Orders & Fulfillment (OMS)** — 8 relationships, 8 inferred
- ← **Inventory & Planning** — 7 relationships, 7 inferred

<details><summary>17 files</summary>

- [cmd/server/main.go](../../cmd/server/main.go)
- [internal/server/VERSION](../../internal/server/VERSION)
- [internal/server/attachment_disposition.go](../../internal/server/attachment_disposition.go)
- [internal/server/cors_boundary.go](../../internal/server/cors_boundary.go)
- [internal/server/handlers_csp.go](../../internal/server/handlers_csp.go)
- [internal/server/method_not_allowed.go](../../internal/server/method_not_allowed.go)
- [internal/server/middleware.go](../../internal/server/middleware.go)
- [internal/server/middleware_app_build.go](../../internal/server/middleware_app_build.go)
- [internal/server/middleware_compress.go](../../internal/server/middleware_compress.go)
- [internal/server/request_envelope.go](../../internal/server/request_envelope.go)
- [internal/server/response_etag.go](../../internal/server/response_etag.go)
- [internal/server/routes.go](../../internal/server/routes.go)
- [internal/server/server_limits.go](../../internal/server/server_limits.go)
- [internal/server/task_tracking.go](../../internal/server/task_tracking.go)
- [internal/server/tenant_host.go](../../internal/server/tenant_host.go)
- [internal/webasset/comment_strip.go](../../internal/webasset/comment_strip.go)
- [internal/webasset/served_files.go](../../internal/webasset/served_files.go)

</details>

#### Error & Message Catalog

The 300+ code standard message catalog and the writeAPIError/writeAPIErrorGeneric envelope every handler returns through. Single choke point for what a user is actually told when something fails.

**Most connected symbols**

- `writeAPIErrorGeneric()` — [internal/server/apierror.go](../../internal/server/apierror.go#L433) · degree 940
- `writeEngineError()` — [internal/server/apierror.go](../../internal/server/apierror.go#L314) · degree 719
- `writeAPIError()` — [internal/server/apierror.go](../../internal/server/apierror.go#L245) · degree 164
- `writeAPIErrorDetail()` — [internal/server/apierror.go](../../internal/server/apierror.go#L259) · degree 63
- `DuplicateKeyRefusal()` — [engines/duplicate_key_refusal.go](../../engines/duplicate_key_refusal.go#L67) · degree 11
- `logForEntry()` — [internal/server/apierror.go](../../internal/server/apierror.go#L200) · degree 11

**Wired to**

- → **Project Documentation** — 3 relationships, 3 inferred
- → **Logging, Alerting & Notifications** — 2 relationships, 2 inferred
- → **Device Printing (PrintBridge)** — 2 relationships, 2 inferred
- → **Document Kernel** — 1 relationship, all extracted
- → **Extension Platform** — 1 relationship, 1 inferred
- → **Persistence & Migrations** — 1 relationship, 1 inferred
- → **Reporting Engine** — 1 relationship, 1 inferred
- → **SPA Shell** — declared: error envelope
- ← **Inventory & Planning** — 148 relationships, 148 inferred
- ← **Warehouse Management (WMS)** — 145 relationships, 145 inferred
- ← **Product Information (PIM)** — 140 relationships, 140 inferred
- ← **Procurement & Vendors** — 122 relationships, 122 inferred
- ← **Cross-module API Handlers** — 120 relationships, 120 inferred
- ← **Finance & General Ledger** — 110 relationships, 110 inferred
- ← **Orders & Fulfillment (OMS)** — 102 relationships, 102 inferred
- ← **Extension Platform** — 97 relationships, 97 inferred

<details><summary>7 files</summary>

- [engines/duplicate_key_refusal.go](../../engines/duplicate_key_refusal.go)
- [internal/server/apierror.go](../../internal/server/apierror.go)
- [internal/server/error_catalog_extensions.go](../../internal/server/error_catalog_extensions.go)
- [internal/server/error_catalog_generated.go](../../internal/server/error_catalog_generated.go)
- [internal/server/error_catalog_wording.go](../../internal/server/error_catalog_wording.go)
- [internal/server/error_help_target.go](../../internal/server/error_help_target.go)
- [internal/server/refusal_hint.go](../../internal/server/refusal_hint.go)

</details>

#### Document Kernel

The metadata-driven Record Type engine — one generic documents table per tenant plus a doctype_meta/doctype_fields registry. ValidateDocument is the shared validation choke point; document numbering, edit windows and status transitions hang off the same spine.

**Most connected symbols**

- `strField()` — [engines/master_data_validation.go](../../engines/master_data_validation.go#L351) · degree 1080
- `NewDocID()` — [engines/docid.go](../../engines/docid.go#L95) · degree 214
- `handleGenericDocInner()` — [internal/server/handlers_core_doc_engine.go](../../internal/server/handlers_core_doc_engine.go#L119) · degree 149
- `checkPermission()` — [internal/server/handlers_core_doc_engine.go](../../internal/server/handlers_core_doc_engine.go#L2092) · degree 105
- `ValidateTransactionalRules()` — [engines/transactional_validation.go](../../engines/transactional_validation.go#L23) · degree 89
- `GetDocTypeMeta()` — [engines/doctype.go](../../engines/doctype.go#L87) · degree 70

**Wired to**

- → **Persistence & Migrations** — 97 relationships, 97 inferred
- → **Procurement & Vendors** — 68 relationships, 68 inferred
- → **Error & Message Catalog** — 46 relationships, 46 inferred
- → **Identity, RBAC & MFA** — 34 relationships, 33 inferred
- → **Product Information (PIM)** — 34 relationships, 34 inferred
- → **Tenancy, Packaging & Settings** — 33 relationships, 32 inferred
- → **Inventory & Planning** — 32 relationships, 29 inferred
- → **Warehouse Management (WMS)** — 29 relationships, 29 inferred
- ← **Procurement & Vendors** — 316 relationships, 313 inferred
- ← **Finance & General Ledger** — 164 relationships, 164 inferred
- ← **Inventory & Planning** — 148 relationships, 144 inferred
- ← **Product Information (PIM)** — 131 relationships, 131 inferred
- ← **CRM & Loyalty** — 129 relationships, 129 inferred
- ← **Orders & Fulfillment (OMS)** — 123 relationships, 123 inferred
- ← **Bulk Data I/O** — 107 relationships, 89 inferred
- ← **Fixed Assets, Service & Quality Management** — 93 relationships, 92 inferred

<details><summary>47 files</summary>

- [engines/action_only_status.go](../../engines/action_only_status.go)
- [engines/doc_unusual_values.go](../../engines/doc_unusual_values.go)
- [engines/docid.go](../../engines/docid.go)
- [engines/doctype.go](../../engines/doctype.go)
- [engines/doctype_field_suggest.go](../../engines/doctype_field_suggest.go)
- [engines/document_edit_window.go](../../engines/document_edit_window.go)
- [engines/document_mirror_fields.go](../../engines/document_mirror_fields.go)
- [engines/document_numbering.go](../../engines/document_numbering.go)
- [engines/document_regions.go](../../engines/document_regions.go)
- [engines/field_cast_guard.go](../../engines/field_cast_guard.go)
- [engines/field_formats.go](../../engines/field_formats.go)
- [engines/field_number_range.go](../../engines/field_number_range.go)
- [engines/hsn_catalog.go](../../engines/hsn_catalog.go)
- [engines/hsn_master.json](../../engines/hsn_master.json)
- [engines/hsn_suggest.go](../../engines/hsn_suggest.go)
- [engines/list_search_scale.go](../../engines/list_search_scale.go)
- [engines/locale_dates.go](../../engines/locale_dates.go)
- [engines/location_code_change.go](../../engines/location_code_change.go)
- [engines/locked_record.go](../../engines/locked_record.go)
- [engines/master_codes.go](../../engines/master_codes.go)
- [engines/master_data_validation.go](../../engines/master_data_validation.go)
- [engines/master_duplicates.go](../../engines/master_duplicates.go)
- [engines/master_merge.go](../../engines/master_merge.go)
- [engines/master_name_case.go](../../engines/master_name_case.go)
- [engines/master_recode.go](../../engines/master_recode.go)
- [engines/number_series.go](../../engines/number_series.go)
- [engines/numbering.go](../../engines/numbering.go)
- [engines/phone.go](../../engines/phone.go)
- [engines/reason_codes.go](../../engines/reason_codes.go)
- [engines/reason_reports.go](../../engines/reason_reports.go)
- [engines/reason_severity_hold.go](../../engines/reason_severity_hold.go)
- [engines/search_identity.go](../../engines/search_identity.go)
- [engines/status_transition.go](../../engines/status_transition.go)
- [engines/transactional_validation.go](../../engines/transactional_validation.go)
- [engines/txn_state.go](../../engines/txn_state.go)
- [engines/unusual_warnings.go](../../engines/unusual_warnings.go)
- [internal/server/handlers_core_doc_engine.go](../../internal/server/handlers_core_doc_engine.go)
- [internal/server/handlers_core_list_search.go](../../internal/server/handlers_core_list_search.go)
- [internal/server/handlers_doc_find.go](../../internal/server/handlers_doc_find.go)
- [internal/server/handlers_doc_unusual.go](../../internal/server/handlers_doc_unusual.go)
- [internal/server/handlers_field_formats.go](../../internal/server/handlers_field_formats.go)
- [internal/server/handlers_hsn.go](../../internal/server/handlers_hsn.go)
- [internal/server/handlers_master_merge.go](../../internal/server/handlers_master_merge.go)
- [internal/server/handlers_reason_codes.go](../../internal/server/handlers_reason_codes.go)
- [public/like-last-time.js](../../public/like-last-time.js)
- [public/reason-picker.js](../../public/reason-picker.js)
- [public/unusual-check.js](../../public/unusual-check.js)

</details>

#### Identity, RBAC & MFA

Login, JWT issue/verify, per-role permissions, TOTP MFA for privileged roles, MFA recovery codes and authenticator re-enrollment, account lockout, password reset, field-level permissions, and (Stage 47.1) the deny-by-default authorization layer: the route-capability registry, the sensitive-field policy, scope semantics, role templates, the SoD conflict catalog and the reviewed/reversible tenant grant migration. 162.15 adds server-side sessions (user_sessions): a real sign-out and an optional server idle limit. 49.2.3 adds passkeys (WebAuthn registration and sign-in, webauthn.go, handlers_passkeys.go, passkey-client.js).

**Most connected symbols**

- `HasFullAccess()` — [engines/roles.go](../../engines/roles.go#L66) · degree 155
- `SignToken()` — [engines/auth.go](../../engines/auth.go#L238) · degree 124
- `requireHRAdmin()` — [internal/server/handlers_admin_identity.go](../../internal/server/handlers_admin_identity.go#L47) · degree 75
- `ResetLiveUserStateCache()` — [engines/auth_livestate.go](../../engines/auth_livestate.go#L230) · degree 61
- `handleLogin()` — [internal/server/handlers_auth.go](../../internal/server/handlers_auth.go#L22) · degree 37
- `ResolveLiveUserState()` — [engines/auth_livestate.go](../../engines/auth_livestate.go#L99) · degree 36

**Wired to**

- → **Persistence & Migrations** — 93 relationships, 93 inferred
- → **Error & Message Catalog** — 90 relationships, 90 inferred
- → **Logging, Alerting & Notifications** — 67 relationships, 67 inferred
- → **Tenancy, Packaging & Settings** — 44 relationships, 44 inferred
- → **Security Baseline & Attack Surface** — 30 relationships, 30 inferred
- → **Extension Platform** — 18 relationships, 18 inferred
- → **Document Kernel** — 13 relationships, 12 inferred
- → **Product Information (PIM)** — 13 relationships, 13 inferred
- ← **Reporting Engine** — 64 relationships, 35 inferred
- ← **Extension Platform** — 40 relationships, 38 inferred
- ← **Security Baseline & Attack Surface** — 37 relationships, 35 inferred
- ← **HR & Payroll** — 36 relationships, 32 inferred
- ← **Bulk Data I/O** — 35 relationships, 33 inferred
- ← **Document Kernel** — 34 relationships, 33 inferred
- ← **Channel Connectors** — 32 relationships, 32 inferred
- ← **Product Information (PIM)** — 30 relationships, 28 inferred

<details><summary>57 files</summary>

- [engines/admin_password_reset.go](../../engines/admin_password_reset.go)
- [engines/auth.go](../../engines/auth.go)
- [engines/auth_livestate.go](../../engines/auth_livestate.go)
- [engines/auth_sessions.go](../../engines/auth_sessions.go)
- [engines/common_passwords.txt](../../engines/common_passwords.txt)
- [engines/creator_owned.go](../../engines/creator_owned.go)
- [engines/field_permissions.go](../../engines/field_permissions.go)
- [engines/identity_access_change.go](../../engines/identity_access_change.go)
- [engines/identity_access_review.go](../../engines/identity_access_review.go)
- [engines/identity_leaver.go](../../engines/identity_leaver.go)
- [engines/identity_lifecycle.go](../../engines/identity_lifecycle.go)
- [engines/location_new_store.go](../../engines/location_new_store.go)
- [engines/mfa.go](../../engines/mfa.go)
- [engines/mfa_recovery.go](../../engines/mfa_recovery.go)
- [engines/mfa_tiers.go](../../engines/mfa_tiers.go)
- [engines/mfa_trusted_devices.go](../../engines/mfa_trusted_devices.go)
- [engines/password_policy.go](../../engines/password_policy.go)
- [engines/password_reset.go](../../engines/password_reset.go)
- [engines/personal_data_register.go](../../engines/personal_data_register.go)
- [engines/privilege_risk.go](../../engines/privilege_risk.go)
- [engines/role_access.go](../../engines/role_access.go)
- [engines/role_grant_change.go](../../engines/role_grant_change.go)
- [engines/role_landing.go](../../engines/role_landing.go)
- [engines/role_screens.go](../../engines/role_screens.go)
- [engines/role_template_migration.go](../../engines/role_template_migration.go)
- [engines/role_templates.go](../../engines/role_templates.go)
- [engines/roles.go](../../engines/roles.go)
- [engines/scope_policy.go](../../engines/scope_policy.go)
- [engines/sensitive_fields.go](../../engines/sensitive_fields.go)
- [engines/sod_catalog.go](../../engines/sod_catalog.go)
- [engines/store_access.go](../../engines/store_access.go)
- [engines/store_access_change.go](../../engines/store_access_change.go)
- [engines/store_view.go](../../engines/store_view.go)
- [engines/user_unlock.go](../../engines/user_unlock.go)
- [engines/webauthn.go](../../engines/webauthn.go)
- [engines/webauthn_store.go](../../engines/webauthn_store.go)
- [internal/server/command_catalog.go](../../internal/server/command_catalog.go)
- [internal/server/command_keys.go](../../internal/server/command_keys.go)
- [internal/server/document_read_rule.go](../../internal/server/document_read_rule.go)
- [internal/server/handlers_access_governance.go](../../internal/server/handlers_access_governance.go)
- [internal/server/handlers_admin_identity.go](../../internal/server/handlers_admin_identity.go)
- [internal/server/handlers_auth.go](../../internal/server/handlers_auth.go)
- [internal/server/handlers_auth_sessions.go](../../internal/server/handlers_auth_sessions.go)
- [internal/server/handlers_mfa_devices.go](../../internal/server/handlers_mfa_devices.go)
- [internal/server/handlers_mfa_recovery.go](../../internal/server/handlers_mfa_recovery.go)
- [internal/server/handlers_passkeys.go](../../internal/server/handlers_passkeys.go)
- [internal/server/handlers_profile.go](../../internal/server/handlers_profile.go)
- [internal/server/handlers_role_access.go](../../internal/server/handlers_role_access.go)
- [internal/server/handlers_store_access.go](../../internal/server/handlers_store_access.go)
- [internal/server/idempotency_audit.go](../../internal/server/idempotency_audit.go)
- [internal/server/page_inventory.go](../../internal/server/page_inventory.go)
- [internal/server/policy_version.go](../../internal/server/policy_version.go)
- [internal/server/route_capabilities.go](../../internal/server/route_capabilities.go)
- [internal/server/route_permissions.go](../../internal/server/route_permissions.go)
- [internal/server/user_unlock.go](../../internal/server/user_unlock.go)
- [public/passkey-client.js](../../public/passkey-client.js)
- [public/view-role-access.js](../../public/view-role-access.js)

</details>

#### Tenancy, Packaging & Settings

Schema-per-tenant provisioning, the sellable product packages (PIM/WMS/OMS/HR/…) and their module entitlements, tenant limits, the settings registry, per-tenant UI label overrides, and the setup-readiness/localization reads the UI uses to tell a user what is not configured yet. Stage 38.7 adds self-service sandbox tenants on top of the same ProvisionTenantSchema baseline: is_sandbox/sandbox_expires_at flag a tenant for auto-expiry (checked at login and on every live session re-check) and for external side effects being turned off (Stage 38.4's webhook delivery checks it), plus a reset (truncate business data, keep login/config) and delete path guarded so neither can ever touch a non-sandbox tenant. Stage 49.1.5 makes the whole lifecycle governed: tenant_lifecycle.go holds the state machine (active ⇄ suspended, → deprovision_requested → purged), the one-time provisioning credential's expiry and rotation record, the append-only evidence trail in public.tenant_lifecycle_events, the four purge preconditions (deprovisioned first, no legal hold, retention elapsed, backup reference) and the post-purge residue proof; suspension is enforced through the tenant gate in auth_livestate.go so it reaches sessions already in flight, and cmd/tenantctl is the operator surface — deliberately a CLI rather than a route, so no role inside the product can reach DROP SCHEMA. Stage 65.6 puts pause/resume and a per-client free trial (tenant_trial.go, public.tenants.trial_ends_at) on the operator's Control Panel; a trial that has ended is refused by the same tenant gate, compared on every read. 50.12 adds the paid side: package change with preview and a downgrade that keeps data (saas_package_transition.go), Razorpay subscriptions behind a small adapter with a signed webhook (saas_subscription.go, handlers_saas_billing.go), metering and quotas (saas_metering.go), GST tax invoices for the subscription (saas_invoice_gst.go), and tenantctl's portable client copy (tenant_portable_export.go).

**Most connected symbols**

- `ProvisionTenantSchema()` — [engines/saas.go](../../engines/saas.go#L66) · degree 295
- `SetSetting()` — [engines/settings_registry.go](../../engines/settings_registry.go#L331) · degree 277
- `GetSettingBool()` — [engines/settings_registry.go](../../engines/settings_registry.go#L208) · degree 158
- `GetSettingInt()` — [engines/settings_registry.go](../../engines/settings_registry.go#L164) · degree 137
- `RegisterSetting()` — [engines/settings_registry.go](../../engines/settings_registry.go#L79) · degree 106
- `GetSettingString()` — [engines/settings_registry.go](../../engines/settings_registry.go#L159) · degree 91

**Wired to**

- → **Persistence & Migrations** — 71 relationships, 71 inferred
- → **Error & Message Catalog** — 56 relationships, 56 inferred
- → **Logging, Alerting & Notifications** — 34 relationships, 31 inferred
- → **Event Outbox & Async Job Runner** — 30 relationships, 30 inferred
- → **Document Kernel** — 27 relationships, 22 inferred
- → **Tax & Statutory** — 27 relationships, 27 inferred
- → **Identity, RBAC & MFA** — 26 relationships, 26 inferred
- → **Extension Platform** — 23 relationships, 23 inferred
- ← **CRM & Loyalty** — 90 relationships, 87 inferred
- ← **Inventory & Planning** — 78 relationships, 74 inferred
- ← **Procurement & Vendors** — 73 relationships, 73 inferred
- ← **Product Information (PIM)** — 59 relationships, 59 inferred
- ← **Orders & Fulfillment (OMS)** — 55 relationships, 53 inferred
- ← **SPA Shell** — 54 relationships, 54 inferred
- ← **Point of Sale** — 47 relationships, 45 inferred
- ← **Finance & General Ledger** — 44 relationships, 39 inferred

<details><summary>102 files</summary>

- [cmd/epicledger/main.go](../../cmd/epicledger/main.go)
- [cmd/installcheck/checks.go](../../cmd/installcheck/checks.go)
- [cmd/installcheck/disk_unix.go](../../cmd/installcheck/disk_unix.go)
- [cmd/installcheck/disk_windows.go](../../cmd/installcheck/disk_windows.go)
- [cmd/installcheck/main.go](../../cmd/installcheck/main.go)
- [cmd/installcheck/mem_linux.go](../../cmd/installcheck/mem_linux.go)
- [cmd/installcheck/mem_other.go](../../cmd/installcheck/mem_other.go)
- [cmd/installcheck/mem_windows.go](../../cmd/installcheck/mem_windows.go)
- [cmd/installcheck/ntp.go](../../cmd/installcheck/ntp.go)
- [cmd/installcheck/secrets.go](../../cmd/installcheck/secrets.go)
- [cmd/journeylab/client.go](../../cmd/journeylab/client.go)
- [cmd/journeylab/cluster.go](../../cmd/journeylab/cluster.go)
- [cmd/journeylab/dbstats.go](../../cmd/journeylab/dbstats.go)
- [cmd/journeylab/evidence.go](../../cmd/journeylab/evidence.go)
- [cmd/journeylab/gate_evidence.go](../../cmd/journeylab/gate_evidence.go)
- [cmd/journeylab/guard.go](../../cmd/journeylab/guard.go)
- [cmd/journeylab/incident.go](../../cmd/journeylab/incident.go)
- [cmd/journeylab/journey_command_replay.go](../../cmd/journeylab/journey_command_replay.go)
- [cmd/journeylab/journeys.go](../../cmd/journeylab/journeys.go)
- [cmd/journeylab/load.go](../../cmd/journeylab/load.go)
- [cmd/journeylab/main.go](../../cmd/journeylab/main.go)
- [cmd/journeylab/metrics.go](../../cmd/journeylab/metrics.go)
- [cmd/journeylab/procstats_other.go](../../cmd/journeylab/procstats_other.go)
- [cmd/journeylab/procstats_windows.go](../../cmd/journeylab/procstats_windows.go)
- [cmd/journeylab/recon.go](../../cmd/journeylab/recon.go)
- [cmd/journeylab/runner.go](../../cmd/journeylab/runner.go)
- [cmd/journeylab/setup.go](../../cmd/journeylab/setup.go)
- [cmd/journeylab/soak.go](../../cmd/journeylab/soak.go)
- [cmd/journeylab/soak_disturb.go](../../cmd/journeylab/soak_disturb.go)
- [cmd/journeylab/soak_import_kill.go](../../cmd/journeylab/soak_import_kill.go)
- [cmd/releasegate/main.go](../../cmd/releasegate/main.go)
- [cmd/releasesign/main.go](../../cmd/releasesign/main.go)
- [cmd/releasever/main.go](../../cmd/releasever/main.go)
- [cmd/synthtenant/main.go](../../cmd/synthtenant/main.go)
- [cmd/synthtenant/sandbox.go](../../cmd/synthtenant/sandbox.go)
- [cmd/tenantctl/main.go](../../cmd/tenantctl/main.go)
- [cmd/upgradegate/main.go](../../cmd/upgradegate/main.go)
- [engines/branding.go](../../engines/branding.go)
- [engines/capability_maturity.go](../../engines/capability_maturity.go)
- [engines/capability_use.go](../../engines/capability_use.go)
- [engines/client_removal_approval.go](../../engines/client_removal_approval.go)
- [engines/golive.go](../../engines/golive.go)
- [engines/golive_graph.go](../../engines/golive_graph.go)
- [engines/golive_import_totals.go](../../engines/golive_import_totals.go)
- [engines/golive_scope.go](../../engines/golive_scope.go)
- [engines/labels.go](../../engines/labels.go)
- [engines/modules.go](../../engines/modules.go)
- [engines/platform_billing.go](../../engines/platform_billing.go)
- [engines/platform_console.go](../../engines/platform_console.go)
- [engines/platform_control_panel.go](../../engines/platform_control_panel.go)
- [engines/platform_support.go](../../engines/platform_support.go)
- [engines/query_baseline.go](../../engines/query_baseline.go)
- [engines/query_explain.go](../../engines/query_explain.go)
- [engines/query_fingerprints.go](../../engines/query_fingerprints.go)
- [engines/release_versions.go](../../engines/release_versions.go)
- [engines/saas.go](../../engines/saas.go)
- [engines/saas_invoice_gst.go](../../engines/saas_invoice_gst.go)
- [engines/saas_metering.go](../../engines/saas_metering.go)
- [engines/saas_package_transition.go](../../engines/saas_package_transition.go)
- [engines/saas_subscription.go](../../engines/saas_subscription.go)
- [engines/sandbox.go](../../engines/sandbox.go)
- [engines/sandbox_effects.go](../../engines/sandbox_effects.go)
- [engines/sandbox_reset.go](../../engines/sandbox_reset.go)
- [engines/settings_definitions.go](../../engines/settings_definitions.go)
- [engines/settings_registry.go](../../engines/settings_registry.go)
- [engines/setup_advisor.go](../../engines/setup_advisor.go)
- [engines/setup_finance_checks.go](../../engines/setup_finance_checks.go)
- [engines/setup_path.go](../../engines/setup_path.go)
- [engines/setup_readiness.go](../../engines/setup_readiness.go)
- [engines/setup_step_history.go](../../engines/setup_step_history.go)
- [engines/setup_try.go](../../engines/setup_try.go)
- [engines/storage_safety.go](../../engines/storage_safety.go)
- [engines/storage_safety_unix.go](../../engines/storage_safety_unix.go)
- [engines/storage_safety_windows.go](../../engines/storage_safety_windows.go)
- [engines/synthetic_tenant.go](../../engines/synthetic_tenant.go)
- [engines/synthetic_tenant_bulk.go](../../engines/synthetic_tenant_bulk.go)
- [engines/synthetic_tenant_flows.go](../../engines/synthetic_tenant_flows.go)
- [engines/synthetic_tenant_footprint.go](../../engines/synthetic_tenant_footprint.go)
- [engines/tenant_lifecycle.go](../../engines/tenant_lifecycle.go)
- [engines/tenant_limits.go](../../engines/tenant_limits.go)
- [engines/tenant_portable_export.go](../../engines/tenant_portable_export.go)
- [engines/tenant_reset.go](../../engines/tenant_reset.go)
- [engines/tenant_trial.go](../../engines/tenant_trial.go)
- [internal/releasegate/collect.go](../../internal/releasegate/collect.go)
- [internal/releasegate/evidence_write.go](../../internal/releasegate/evidence_write.go)
- [internal/releasegate/gate.go](../../internal/releasegate/gate.go)
- [internal/releasegate/record.go](../../internal/releasegate/record.go)
- [internal/releasever/releasever.go](../../internal/releasever/releasever.go)
- [internal/server/handlers_branding.go](../../internal/server/handlers_branding.go)
- [internal/server/handlers_control_panel.go](../../internal/server/handlers_control_panel.go)
- [internal/server/handlers_golive.go](../../internal/server/handlers_golive.go)
- [internal/server/handlers_platform_billing.go](../../internal/server/handlers_platform_billing.go)
- [internal/server/handlers_platform_console.go](../../internal/server/handlers_platform_console.go)
- [internal/server/handlers_platform_support.go](../../internal/server/handlers_platform_support.go)
- [internal/server/handlers_saas_billing.go](../../internal/server/handlers_saas_billing.go)
- [internal/server/handlers_sandbox.go](../../internal/server/handlers_sandbox.go)
- [internal/server/handlers_settings.go](../../internal/server/handlers_settings.go)
- [internal/server/handlers_setup_advisor.go](../../internal/server/handlers_setup_advisor.go)
- [internal/server/handlers_setup_path.go](../../internal/server/handlers_setup_path.go)
- [public/client-bill-print.js](../../public/client-bill-print.js)
- [public/client-bill-print.test.mjs](../../public/client-bill-print.test.mjs)
- [public/client-billing.css](../../public/client-billing.css)

</details>

#### Approval Engine (maker-checker)

Amount-banded approval rules, submit → decide → log, bulk decisions, and reset-to-pending when an approved document is edited. Every approval-gated flow in the system routes through this one engine rather than rolling its own.

**Most connected symbols**

- `DecideApproval()` — [engines/approval.go](../../engines/approval.go#L456) · degree 138
- `SubmitForApproval()` — [engines/approval.go](../../engines/approval.go#L296) · degree 108
- `RegisterApprovalDecisionHook()` — [engines/approval_hooks.go](../../engines/approval_hooks.go#L24) · degree 36
- `ListTaskInbox()` — [engines/task_inbox.go](../../engines/task_inbox.go#L118) · degree 31
- `fetchDocument()` — [engines/approval.go](../../engines/approval.go#L211) · degree 23
- `IsApprovalGated()` — [engines/approval.go](../../engines/approval.go#L201) · degree 21

**Wired to**

- → **Persistence & Migrations** — 19 relationships, 19 inferred
- → **Tenancy, Packaging & Settings** — 17 relationships, 14 inferred
- → **Finance & General Ledger** — 13 relationships, 13 inferred
- → **Procurement & Vendors** — 12 relationships, 12 inferred
- → **Logging, Alerting & Notifications** — 8 relationships, 8 inferred
- → **Product Information (PIM)** — 8 relationships, 8 inferred
- → **Identity, RBAC & MFA** — 7 relationships, 6 inferred
- → **Document Kernel** — 6 relationships, 6 inferred
- ← **Inventory & Planning** — 29 relationships, 29 inferred
- ← **Finance & General Ledger** — 28 relationships, 28 inferred
- ← **Procurement & Vendors** — 27 relationships, 27 inferred
- ← **CRM & Loyalty** — 23 relationships, 21 inferred
- ← **Cross-module API Handlers** — 13 relationships, 13 inferred
- ← **Product Information (PIM)** — 13 relationships, 13 inferred
- ← **Document Kernel** — 12 relationships, 10 inferred
- ← **Point of Sale** — 11 relationships, 11 inferred

<details><summary>13 files</summary>

- [engines/approval.go](../../engines/approval.go)
- [engines/approval_batch.go](../../engines/approval_batch.go)
- [engines/approval_hooks.go](../../engines/approval_hooks.go)
- [engines/approval_own_decisions.go](../../engines/approval_own_decisions.go)
- [engines/approval_reminders.go](../../engines/approval_reminders.go)
- [engines/approval_send_back.go](../../engines/approval_send_back.go)
- [engines/approval_threshold_split.go](../../engines/approval_threshold_split.go)
- [engines/task_inbox.go](../../engines/task_inbox.go)
- [engines/task_inbox_batch.go](../../engines/task_inbox_batch.go)
- [engines/task_inbox_today.go](../../engines/task_inbox_today.go)
- [internal/server/handlers_approval_batch.go](../../internal/server/handlers_approval_batch.go)
- [internal/server/handlers_task_inbox.go](../../internal/server/handlers_task_inbox.go)
- [public/approval-drawer.js](../../public/approval-drawer.js)

</details>

#### Persistence & Migrations

The Postgres connection, GetTenantSchema/SetSearchPath (the tenant boundary, enforced at the SQL layer), the migration runner, and every incremental migration file.

**Most connected symbols**

- `GetTenantSchema()` — [db/db.go](../../db/db.go#L154) · degree 2638
- `InitDB()` — [db/db.go](../../db/db.go#L60) · degree 1161
- `SetSearchPath()` — [db/db.go](../../db/db.go#L238) · degree 120
- `SyncTenantSchemaTx()` — [db/tenant_schema_sync.go](../../db/tenant_schema_sync.go#L203) · degree 16
- `ConnStringFromEnv()` — [db/db.go](../../db/db.go#L43) · degree 10
- `pqConn` — [db/query_cancel.go](../../db/query_cancel.go#L89) · degree 10

**Wired to**

- → **Product Information (PIM)** — 1 relationship, 1 inferred
- → **Tenancy, Packaging & Settings** — 1 relationship, all extracted
- ← **Product Information (PIM)** — 210 relationships, 210 inferred
- ← **Warehouse Management (WMS)** — 210 relationships, 210 inferred
- ← **Finance & General Ledger** — 209 relationships, 209 inferred
- ← **Inventory & Planning** — 169 relationships, 169 inferred
- ← **Procurement & Vendors** — 150 relationships, 150 inferred
- ← **Point of Sale** — 133 relationships, 133 inferred
- ← **Orders & Fulfillment (OMS)** — 114 relationships, 114 inferred
- ← **Document Kernel** — 97 relationships, 97 inferred

<details><summary>582 files</summary>

- [db/db.go](../../db/db.go)
- [db/migrate.go](../../db/migrate.go)
- [db/migrations/migration.sql](../../db/migrations/migration.sql)
- [db/migrations/migrations_phase3.sql](../../db/migrations/migrations_phase3.sql)
- [db/migrations/migrations_stage101_crm_platform.sql](../../db/migrations/migrations_stage101_crm_platform.sql)
- [db/migrations/migrations_stage102_store_app.sql](../../db/migrations/migrations_stage102_store_app.sql)
- [db/migrations/migrations_stage106_4_stock_default_rows.sql](../../db/migrations/migrations_stage106_4_stock_default_rows.sql)
- [db/migrations/migrations_stage106_6_store_view.sql](../../db/migrations/migrations_stage106_6_store_view.sql)
- [db/migrations/migrations_stage107_stock_location_physical.sql](../../db/migrations/migrations_stage107_stock_location_physical.sql)
- [db/migrations/migrations_stage108_location_level_types.sql](../../db/migrations/migrations_stage108_location_level_types.sql)
- [db/migrations/migrations_stage113_1_product_type_sticker_template.sql](../../db/migrations/migrations_stage113_1_product_type_sticker_template.sql)
- [db/migrations/migrations_stage114_6_mrp_rules.sql](../../db/migrations/migrations_stage114_6_mrp_rules.sql)
- [db/migrations/migrations_stage115_1_series_year_position.sql](../../db/migrations/migrations_stage115_1_series_year_position.sql)
- [db/migrations/migrations_stage125_2_platform_support_user.sql](../../db/migrations/migrations_stage125_2_platform_support_user.sql)
- [db/migrations/migrations_stage125_4_clients_admin_role.sql](../../db/migrations/migrations_stage125_4_clients_admin_role.sql)
- [db/migrations/migrations_stage125_8_mfa_trusted_devices.sql](../../db/migrations/migrations_stage125_8_mfa_trusted_devices.sql)
- [db/migrations/migrations_stage127_3_other_documents_print_kind.sql](../../db/migrations/migrations_stage127_3_other_documents_print_kind.sql)
- [db/migrations/migrations_stage127_4_print_profiles.sql](../../db/migrations/migrations_stage127_4_print_profiles.sql)
- [db/migrations/migrations_stage127_6_document_print_history.sql](../../db/migrations/migrations_stage127_6_document_print_history.sql)
- [db/migrations/migrations_stage130_10_po_expected_delivery.sql](../../db/migrations/migrations_stage130_10_po_expected_delivery.sql)
- [db/migrations/migrations_stage130_13_wave_pick_confirmations.sql](../../db/migrations/migrations_stage130_13_wave_pick_confirmations.sql)
- [db/migrations/migrations_stage130_15_material_issue.sql](../../db/migrations/migrations_stage130_15_material_issue.sql)
- [db/migrations/migrations_stage130_16_1_print_issue.sql](../../db/migrations/migrations_stage130_16_1_print_issue.sql)
- [db/migrations/migrations_stage130_16_2_po_terms_grn_logistics.sql](../../db/migrations/migrations_stage130_16_2_po_terms_grn_logistics.sql)
- [db/migrations/migrations_stage130_16_3_delivery_challan.sql](../../db/migrations/migrations_stage130_16_3_delivery_challan.sql)
- [db/migrations/migrations_stage130_16_3_strict_posting_transitions.sql](../../db/migrations/migrations_stage130_16_3_strict_posting_transitions.sql)
- [db/migrations/migrations_stage130_16_4_job_work.sql](../../db/migrations/migrations_stage130_16_4_job_work.sql)
- [db/migrations/migrations_stage130_16_4_strict_money_stock_transitions.sql](../../db/migrations/migrations_stage130_16_4_strict_money_stock_transitions.sql)
- [db/migrations/migrations_stage130_16_5_print_profiles_rest.sql](../../db/migrations/migrations_stage130_16_5_print_profiles_rest.sql)
- [db/migrations/migrations_stage130_16_6_ewaybill.sql](../../db/migrations/migrations_stage130_16_6_ewaybill.sql)
- [db/migrations/migrations_stage130_16_7_reconciliation_results.sql](../../db/migrations/migrations_stage130_16_7_reconciliation_results.sql)
- [db/migrations/migrations_stage130_1_grn_lines_length.sql](../../db/migrations/migrations_stage130_1_grn_lines_length.sql)
- [db/migrations/migrations_stage130_6_short_document_series.sql](../../db/migrations/migrations_stage130_6_short_document_series.sql)
- [db/migrations/migrations_stage130_8_gift_card_numbers_sealed.sql](../../db/migrations/migrations_stage130_8_gift_card_numbers_sealed.sql)
- [db/migrations/migrations_stage130_9_audit_editor_reason.sql](../../db/migrations/migrations_stage130_9_audit_editor_reason.sql)
- [db/migrations/migrations_stage130_9_item_tax_change.sql](../../db/migrations/migrations_stage130_9_item_tax_change.sql)
- [db/migrations/migrations_stage130_9_negative_stock_product_type.sql](../../db/migrations/migrations_stage130_9_negative_stock_product_type.sql)
- [db/migrations/migrations_stage130_9_store_item_rules.sql](../../db/migrations/migrations_stage130_9_store_item_rules.sql)
- [db/migrations/migrations_stage132_19_business_day.sql](../../db/migrations/migrations_stage132_19_business_day.sql)
- [db/migrations/migrations_stage134_1_reprint_mrp_code.sql](../../db/migrations/migrations_stage134_1_reprint_mrp_code.sql)
- [db/migrations/migrations_stage134_3_inbound_webhook_receipts.sql](../../db/migrations/migrations_stage134_3_inbound_webhook_receipts.sql)
- [db/migrations/migrations_stage135_23_stock_location_backfill.sql](../../db/migrations/migrations_stage135_23_stock_location_backfill.sql)
- [db/migrations/migrations_stage137_1_printer_preset.sql](../../db/migrations/migrations_stage137_1_printer_preset.sql)
- [db/migrations/migrations_stage139_user_shortcuts.sql](../../db/migrations/migrations_stage139_user_shortcuts.sql)
- [db/migrations/migrations_stage140_12_guide_enhancement.sql](../../db/migrations/migrations_stage140_12_guide_enhancement.sql)
- [db/migrations/migrations_stage140_13_state_sweep_indexes_49_18_2.sql](../../db/migrations/migrations_stage140_13_state_sweep_indexes_49_18_2.sql)
- [db/migrations/migrations_stage140_13_strict_transitions_49_5_3c.sql](../../db/migrations/migrations_stage140_13_strict_transitions_49_5_3c.sql)
- [db/migrations/migrations_stage140_14_3_store_manager_grn.sql](../../db/migrations/migrations_stage140_14_3_store_manager_grn.sql)
- [db/migrations/migrations_stage146_100_strict_transitions_49_5_3e.sql](../../db/migrations/migrations_stage146_100_strict_transitions_49_5_3e.sql)
- [db/migrations/migrations_stage146_1_4_reorder_position.sql](../../db/migrations/migrations_stage146_1_4_reorder_position.sql)
- [db/migrations/migrations_stage146_2_3_no_points_items.sql](../../db/migrations/migrations_stage146_2_3_no_points_items.sql)
- [db/migrations/migrations_stage146_2_6_points_transfer.sql](../../db/migrations/migrations_stage146_2_6_points_transfer.sql)
- [db/migrations/migrations_stage146_2_7_occasion_online_points.sql](../../db/migrations/migrations_stage146_2_7_occasion_online_points.sql)
- [db/migrations/migrations_stage146_2_loyalty_scheme.sql](../../db/migrations/migrations_stage146_2_loyalty_scheme.sql)
- [db/migrations/migrations_stage146_3_7_14_15_putaway.sql](../../db/migrations/migrations_stage146_3_7_14_15_putaway.sql)
- [db/migrations/migrations_stage146_3_8_gate_entry.sql](../../db/migrations/migrations_stage146_3_8_gate_entry.sql)
- [db/migrations/migrations_stage146_3_bin_rules.sql](../../db/migrations/migrations_stage146_3_bin_rules.sql)
- [db/migrations/migrations_stage146_3_piece_codes_work_queue.sql](../../db/migrations/migrations_stage146_3_piece_codes_work_queue.sql)
- [db/migrations/migrations_stage146_3_transfer_policy.sql](../../db/migrations/migrations_stage146_3_transfer_policy.sql)
- [db/migrations/migrations_stage146_4_1_marketplace_invoice_no.sql](../../db/migrations/migrations_stage146_4_1_marketplace_invoice_no.sql)
- [db/migrations/migrations_stage146_4_1_unicommerce_platform.sql](../../db/migrations/migrations_stage146_4_1_unicommerce_platform.sql)
- [db/migrations/migrations_stage146_4_5_channel_listings.sql](../../db/migrations/migrations_stage146_4_5_channel_listings.sql)
- [db/migrations/migrations_stage146_4_6_purchasing.sql](../../db/migrations/migrations_stage146_4_6_purchasing.sql)
- [db/migrations/migrations_stage146_4_ship_limits.sql](../../db/migrations/migrations_stage146_4_ship_limits.sql)
- [db/migrations/migrations_stage146_5_11_attribute_types.sql](../../db/migrations/migrations_stage146_5_11_attribute_types.sql)
- [db/migrations/migrations_stage146_5_12_product_relations.sql](../../db/migrations/migrations_stage146_5_12_product_relations.sql)
- [db/migrations/migrations_stage146_5_13_pim_small_slices.sql](../../db/migrations/migrations_stage146_5_13_pim_small_slices.sql)
- [db/migrations/migrations_stage146_5_1_shopify_images_hash.sql](../../db/migrations/migrations_stage146_5_1_shopify_images_hash.sql)
- [db/migrations/migrations_stage146_5_2_channel_templates.sql](../../db/migrations/migrations_stage146_5_2_channel_templates.sql)
- [db/migrations/migrations_stage146_5_3_pim_value_maps.sql](../../db/migrations/migrations_stage146_5_3_pim_value_maps.sql)
- [db/migrations/migrations_stage146_5_6_pim_feeds.sql](../../db/migrations/migrations_stage146_5_6_pim_feeds.sql)
- [db/migrations/migrations_stage146_5_7_10_conditions_checklist.sql](../../db/migrations/migrations_stage146_5_7_10_conditions_checklist.sql)
- [db/migrations/migrations_stage146_99_strict_transitions_49_5_3d.sql](../../db/migrations/migrations_stage146_99_strict_transitions_49_5_3d.sql)
- [db/migrations/migrations_stage148_100_strict_transitions_49_5_3g.sql](../../db/migrations/migrations_stage148_100_strict_transitions_49_5_3g.sql)
- [db/migrations/migrations_stage148_101_strict_transitions_49_5_3h.sql](../../db/migrations/migrations_stage148_101_strict_transitions_49_5_3h.sql)
- [db/migrations/migrations_stage148_11_po_line_tolerance.sql](../../db/migrations/migrations_stage148_11_po_line_tolerance.sql)
- [db/migrations/migrations_stage148_12_purchase_rate_history.sql](../../db/migrations/migrations_stage148_12_purchase_rate_history.sql)
- [db/migrations/migrations_stage148_14_requisition_lines.sql](../../db/migrations/migrations_stage148_14_requisition_lines.sql)
- [db/migrations/migrations_stage148_15_vendor_advance.sql](../../db/migrations/migrations_stage148_15_vendor_advance.sql)
- [db/migrations/migrations_stage148_16_memo_stock.sql](../../db/migrations/migrations_stage148_16_memo_stock.sql)
- [db/migrations/migrations_stage148_17_vendor_rebates.sql](../../db/migrations/migrations_stage148_17_vendor_rebates.sql)
- [db/migrations/migrations_stage148_18_vendor_po_link.sql](../../db/migrations/migrations_stage148_18_vendor_po_link.sql)
- [db/migrations/migrations_stage148_19_42_expense_bill_itc.sql](../../db/migrations/migrations_stage148_19_42_expense_bill_itc.sql)
- [db/migrations/migrations_stage148_1_moving_cost.sql](../../db/migrations/migrations_stage148_1_moving_cost.sql)
- [db/migrations/migrations_stage148_20_21_journal_dimensions_templates.sql](../../db/migrations/migrations_stage148_20_21_journal_dimensions_templates.sql)
- [db/migrations/migrations_stage148_22_23_25_setoff_gstr1_lock.sql](../../db/migrations/migrations_stage148_22_23_25_setoff_gstr1_lock.sql)
- [db/migrations/migrations_stage148_26_29_b2b_pricing_quote_expiry.sql](../../db/migrations/migrations_stage148_26_29_b2b_pricing_quote_expiry.sql)
- [db/migrations/migrations_stage148_28_return_dispositions.sql](../../db/migrations/migrations_stage148_28_return_dispositions.sql)
- [db/migrations/migrations_stage148_30_sales_incentives.sql](../../db/migrations/migrations_stage148_30_sales_incentives.sql)
- [db/migrations/migrations_stage148_31_32_wholesale.sql](../../db/migrations/migrations_stage148_31_32_wholesale.sql)
- [db/migrations/migrations_stage148_33_inspection_by_rule.sql](../../db/migrations/migrations_stage148_33_inspection_by_rule.sql)
- [db/migrations/migrations_stage148_35_pack_units.sql](../../db/migrations/migrations_stage148_35_pack_units.sql)
- [db/migrations/migrations_stage148_36_custom_orders.sql](../../db/migrations/migrations_stage148_36_custom_orders.sql)
- [db/migrations/migrations_stage148_37_ai_access.sql](../../db/migrations/migrations_stage148_37_ai_access.sql)
- [db/migrations/migrations_stage148_38_39_goods_before_po_po_rules.sql](../../db/migrations/migrations_stage148_38_39_goods_before_po_po_rules.sql)
- [db/migrations/migrations_stage148_3_credit_control.sql](../../db/migrations/migrations_stage148_3_credit_control.sql)
- [db/migrations/migrations_stage148_40_piece_attributes.sql](../../db/migrations/migrations_stage148_40_piece_attributes.sql)
- [db/migrations/migrations_stage148_43_brand_restrictions.sql](../../db/migrations/migrations_stage148_43_brand_restrictions.sql)
- [db/migrations/migrations_stage148_47_po_rule_role_check.sql](../../db/migrations/migrations_stage148_47_po_rule_role_check.sql)
- [db/migrations/migrations_stage148_4_5_accounts_by_group.sql](../../db/migrations/migrations_stage148_4_5_accounts_by_group.sql)
- [db/migrations/migrations_stage148_4b_party_control_accounts.sql](../../db/migrations/migrations_stage148_4b_party_control_accounts.sql)
- [db/migrations/migrations_stage148_6_vendor_price_agreements.sql](../../db/migrations/migrations_stage148_6_vendor_price_agreements.sql)
- [db/migrations/migrations_stage148_8_charge_codes.sql](../../db/migrations/migrations_stage148_8_charge_codes.sql)
- [db/migrations/migrations_stage148_98_api_credential_purpose.sql](../../db/migrations/migrations_stage148_98_api_credential_purpose.sql)
- [db/migrations/migrations_stage148_99_strict_transitions_49_5_3f.sql](../../db/migrations/migrations_stage148_99_strict_transitions_49_5_3f.sql)
- [db/migrations/migrations_stage148_9_10_vendor_master.sql](../../db/migrations/migrations_stage148_9_10_vendor_master.sql)
- [db/migrations/migrations_stage14a_modules.sql](../../db/migrations/migrations_stage14a_modules.sql)
- [db/migrations/migrations_stage14b_versioning.sql](../../db/migrations/migrations_stage14b_versioning.sql)
- [db/migrations/migrations_stage14c_pipeline.sql](../../db/migrations/migrations_stage14c_pipeline.sql)
- [db/migrations/migrations_stage14d_patchintake.sql](../../db/migrations/migrations_stage14d_patchintake.sql)
- [db/migrations/migrations_stage14e_extensions.sql](../../db/migrations/migrations_stage14e_extensions.sql)
- [db/migrations/migrations_stage14f_security.sql](../../db/migrations/migrations_stage14f_security.sql)
- [db/migrations/migrations_stage154_5_printer_skew.sql](../../db/migrations/migrations_stage154_5_printer_skew.sql)
- [db/migrations/migrations_stage162_15_user_sessions.sql](../../db/migrations/migrations_stage162_15_user_sessions.sql)
- [db/migrations/migrations_stage164_1_stock_ledger_key_index.sql](../../db/migrations/migrations_stage164_1_stock_ledger_key_index.sql)
- [db/migrations/migrations_stage165_1_privacy_approver_favourites.sql](../../db/migrations/migrations_stage165_1_privacy_approver_favourites.sql)
- [db/migrations/migrations_stage166_1_loyalty_tier_spend_indexes.sql](../../db/migrations/migrations_stage166_1_loyalty_tier_spend_indexes.sql)
- [db/migrations/migrations_stage168_10_scheduled_item_changes.sql](../../db/migrations/migrations_stage168_10_scheduled_item_changes.sql)
- [db/migrations/migrations_stage168_12_category_attribute_rules.sql](../../db/migrations/migrations_stage168_12_category_attribute_rules.sql)
- [db/migrations/migrations_stage168_15_regulated_attribute_values.sql](../../db/migrations/migrations_stage168_15_regulated_attribute_values.sql)
- [db/migrations/migrations_stage168_1_purchase_contract.sql](../../db/migrations/migrations_stage168_1_purchase_contract.sql)
- [db/migrations/migrations_stage168_2_service_po_entry_sheet.sql](../../db/migrations/migrations_stage168_2_service_po_entry_sheet.sql)
- [db/migrations/migrations_stage168_3_vendor_onboarding.sql](../../db/migrations/migrations_stage168_3_vendor_onboarding.sql)
- [db/migrations/migrations_stage168_5_item_lifecycle.sql](../../db/migrations/migrations_stage168_5_item_lifecycle.sql)
- [db/migrations/migrations_stage168_6_assortment.sql](../../db/migrations/migrations_stage168_6_assortment.sql)
- [db/migrations/migrations_stage168_7_markdown_plan.sql](../../db/migrations/migrations_stage168_7_markdown_plan.sql)
- [db/migrations/migrations_stage168_9_item_merge.sql](../../db/migrations/migrations_stage168_9_item_merge.sql)
- [db/migrations/migrations_stage169_1_item_skip_cycle_count.sql](../../db/migrations/migrations_stage169_1_item_skip_cycle_count.sql)
- [db/migrations/migrations_stage169_2_carrier_claims_freight_invoices.sql](../../db/migrations/migrations_stage169_2_carrier_claims_freight_invoices.sql)
- [db/migrations/migrations_stage16_field_permissions.sql](../../db/migrations/migrations_stage16_field_permissions.sql)
- [db/migrations/migrations_stage170_10_production_costing.sql](../../db/migrations/migrations_stage170_10_production_costing.sql)
- [db/migrations/migrations_stage170_14_lot_genealogy.sql](../../db/migrations/migrations_stage170_14_lot_genealogy.sql)
- [db/migrations/migrations_stage170_15_aql_sampling.sql](../../db/migrations/migrations_stage170_15_aql_sampling.sql)
- [db/migrations/migrations_stage170_16_supplier_scar.sql](../../db/migrations/migrations_stage170_16_supplier_scar.sql)
- [db/migrations/migrations_stage170_17_hr_positions.sql](../../db/migrations/migrations_stage170_17_hr_positions.sql)
- [db/migrations/migrations_stage170_18_hr_recruitment.sql](../../db/migrations/migrations_stage170_18_hr_recruitment.sql)
- [db/migrations/migrations_stage170_1_gl_source_line.sql](../../db/migrations/migrations_stage170_1_gl_source_line.sql)
- [db/migrations/migrations_stage170_20_disciplinary_case.sql](../../db/migrations/migrations_stage170_20_disciplinary_case.sql)
- [db/migrations/migrations_stage170_21_training_expiry.sql](../../db/migrations/migrations_stage170_21_training_expiry.sql)
- [db/migrations/migrations_stage170_22_appraisal_calibration.sql](../../db/migrations/migrations_stage170_22_appraisal_calibration.sql)
- [db/migrations/migrations_stage170_23_salary_tax_lwf.sql](../../db/migrations/migrations_stage170_23_salary_tax_lwf.sql)
- [db/migrations/migrations_stage170_24_benefits.sql](../../db/migrations/migrations_stage170_24_benefits.sql)
- [db/migrations/migrations_stage170_25_salary_revision.sql](../../db/migrations/migrations_stage170_25_salary_revision.sql)
- [db/migrations/migrations_stage170_28_holiday_calendar.sql](../../db/migrations/migrations_stage170_28_holiday_calendar.sql)
- [db/migrations/migrations_stage170_29_expense_limits.sql](../../db/migrations/migrations_stage170_29_expense_limits.sql)
- [db/migrations/migrations_stage170_2_bank_match_parts.sql](../../db/migrations/migrations_stage170_2_bank_match_parts.sql)
- [db/migrations/migrations_stage170_30_employee_advances.sql](../../db/migrations/migrations_stage170_30_employee_advances.sql)
- [db/migrations/migrations_stage170_31_timesheets.sql](../../db/migrations/migrations_stage170_31_timesheets.sql)
- [db/migrations/migrations_stage170_32_project_milestones_budget.sql](../../db/migrations/migrations_stage170_32_project_milestones_budget.sql)
- [db/migrations/migrations_stage170_33_project_revenue_recognition.sql](../../db/migrations/migrations_stage170_33_project_revenue_recognition.sql)
- [db/migrations/migrations_stage170_34_service_sla.sql](../../db/migrations/migrations_stage170_34_service_sla.sql)
- [db/migrations/migrations_stage170_35_gstr1_filed_rows.sql](../../db/migrations/migrations_stage170_35_gstr1_filed_rows.sql)
- [db/migrations/migrations_stage170_36_gstr2b_reconcile.sql](../../db/migrations/migrations_stage170_36_gstr2b_reconcile.sql)
- [db/migrations/migrations_stage170_37_export_lut.sql](../../db/migrations/migrations_stage170_37_export_lut.sql)
- [db/migrations/migrations_stage170_38_retention_policies.sql](../../db/migrations/migrations_stage170_38_retention_policies.sql)
- [db/migrations/migrations_stage170_41_data_quality_issues.sql](../../db/migrations/migrations_stage170_41_data_quality_issues.sql)
- [db/migrations/migrations_stage170_4_payment_bank_response.sql](../../db/migrations/migrations_stage170_4_payment_bank_response.sql)
- [db/migrations/migrations_stage170_5_leases.sql](../../db/migrations/migrations_stage170_5_leases.sql)
- [db/migrations/migrations_stage170_5_rou_accumulated_depreciation.sql](../../db/migrations/migrations_stage170_5_rou_accumulated_depreciation.sql)
- [db/migrations/migrations_stage170_6_capital_work_in_progress.sql](../../db/migrations/migrations_stage170_6_capital_work_in_progress.sql)
- [db/migrations/migrations_stage170_7_asset_adjustment.sql](../../db/migrations/migrations_stage170_7_asset_adjustment.sql)
- [db/migrations/migrations_stage170_7_retained_earnings.sql](../../db/migrations/migrations_stage170_7_retained_earnings.sql)
- [db/migrations/migrations_stage170_8_maintenance_order_cost.sql](../../db/migrations/migrations_stage170_8_maintenance_order_cost.sql)
- [db/migrations/migrations_stage170_9_meter_maintenance.sql](../../db/migrations/migrations_stage170_9_meter_maintenance.sql)
- [db/migrations/migrations_stage176_2_travel_requests.sql](../../db/migrations/migrations_stage176_2_travel_requests.sql)
- [db/migrations/migrations_stage176_3_corporate_cards.sql](../../db/migrations/migrations_stage176_3_corporate_cards.sql)
- [db/migrations/migrations_stage176_4_service_visits.sql](../../db/migrations/migrations_stage176_4_service_visits.sql)
- [db/migrations/migrations_stage176_5_service_articles.sql](../../db/migrations/migrations_stage176_5_service_articles.sql)
- [db/migrations/migrations_stage176_6_instrument_calibration.sql](../../db/migrations/migrations_stage176_6_instrument_calibration.sql)
- [db/migrations/migrations_stage178_1_bootstrap_accounts.sql](../../db/migrations/migrations_stage178_1_bootstrap_accounts.sql)
- [db/migrations/migrations_stage178_2_service_ticket_series.sql](../../db/migrations/migrations_stage178_2_service_ticket_series.sql)
- [db/migrations/migrations_stage17_soft_delete.sql](../../db/migrations/migrations_stage17_soft_delete.sql)
- [db/migrations/migrations_stage17c_accounting_periods.sql](../../db/migrations/migrations_stage17c_accounting_periods.sql)
- [db/migrations/migrations_stage17d_gst_accounts.sql](../../db/migrations/migrations_stage17d_gst_accounts.sql)
- [db/migrations/migrations_stage17e_transfer_orders.sql](../../db/migrations/migrations_stage17e_transfer_orders.sql)
- [db/migrations/migrations_stage17f_purchase_requisition.sql](../../db/migrations/migrations_stage17f_purchase_requisition.sql)
- [db/migrations/migrations_stage17g_vendor_invoice.sql](../../db/migrations/migrations_stage17g_vendor_invoice.sql)
- [db/migrations/migrations_stage17h_location_masters.sql](../../db/migrations/migrations_stage17h_location_masters.sql)
- [db/migrations/migrations_stage185_1_upi_tender_qr.sql](../../db/migrations/migrations_stage185_1_upi_tender_qr.sql)
- [db/migrations/migrations_stage185_2_upi_statement_rows.sql](../../db/migrations/migrations_stage185_2_upi_statement_rows.sql)
- [db/migrations/migrations_stage18_core_module_fix.sql](../../db/migrations/migrations_stage18_core_module_fix.sql)
- [db/migrations/migrations_stage201_1_item_alias.sql](../../db/migrations/migrations_stage201_1_item_alias.sql)
- [db/migrations/migrations_stage205_15_api_key_docs_and_alerts.sql](../../db/migrations/migrations_stage205_15_api_key_docs_and_alerts.sql)
- [db/migrations/migrations_stage205_4_api_key_owner.sql](../../db/migrations/migrations_stage205_4_api_key_owner.sql)
- [db/migrations/migrations_stage206_3_system_error_resolve.sql](../../db/migrations/migrations_stage206_3_system_error_resolve.sql)
- [db/migrations/migrations_stage207_1_data_heals.sql](../../db/migrations/migrations_stage207_1_data_heals.sql)
- [db/migrations/migrations_stage20_13_offline_pos_sync.sql](../../db/migrations/migrations_stage20_13_offline_pos_sync.sql)
- [db/migrations/migrations_stage20a_pos_maturity.sql](../../db/migrations/migrations_stage20a_pos_maturity.sql)
- [db/migrations/migrations_stage20b_wms_maturity.sql](../../db/migrations/migrations_stage20b_wms_maturity.sql)
- [db/migrations/migrations_stage20c_finance_maturity.sql](../../db/migrations/migrations_stage20c_finance_maturity.sql)
- [db/migrations/migrations_stage20d_reports_engine.sql](../../db/migrations/migrations_stage20d_reports_engine.sql)
- [db/migrations/migrations_stage213_2_print_profile_party_user.sql](../../db/migrations/migrations_stage213_2_print_profile_party_user.sql)
- [db/migrations/migrations_stage213_5_print_profile_extra_prints.sql](../../db/migrations/migrations_stage213_5_print_profile_extra_prints.sql)
- [db/migrations/migrations_stage215_7_offer_types.sql](../../db/migrations/migrations_stage215_7_offer_types.sql)
- [db/migrations/migrations_stage21_user_profile.sql](../../db/migrations/migrations_stage21_user_profile.sql)
- [db/migrations/migrations_stage248_2_lookup_indexes.sql](../../db/migrations/migrations_stage248_2_lookup_indexes.sql)
- [db/migrations/migrations_stage24_addendum_data_integrity.sql](../../db/migrations/migrations_stage24_addendum_data_integrity.sql)
- [db/migrations/migrations_stage24_addendum_offline_heartbeat.sql](../../db/migrations/migrations_stage24_addendum_offline_heartbeat.sql)
- [db/migrations/migrations_stage24_security.sql](../../db/migrations/migrations_stage24_security.sql)
- [db/migrations/migrations_stage24b_deferred_hardening.sql](../../db/migrations/migrations_stage24b_deferred_hardening.sql)
- [db/migrations/migrations_stage251_2_printer_align_confirmed.sql](../../db/migrations/migrations_stage251_2_printer_align_confirmed.sql)
- [db/migrations/migrations_stage25_ops_status.sql](../../db/migrations/migrations_stage25_ops_status.sql)
- [db/migrations/migrations_stage263_4_os_printer_name.sql](../../db/migrations/migrations_stage263_4_os_printer_name.sql)
- [db/migrations/migrations_stage267_3_material_issue_requested_by.sql](../../db/migrations/migrations_stage267_3_material_issue_requested_by.sql)
- [db/migrations/migrations_stage26_10_1_stock_ledger.sql](../../db/migrations/migrations_stage26_10_1_stock_ledger.sql)
- [db/migrations/migrations_stage26_10_4_scheduled_reports.sql](../../db/migrations/migrations_stage26_10_4_scheduled_reports.sql)
- [db/migrations/migrations_stage26_10_7_report_perf.sql](../../db/migrations/migrations_stage26_10_7_report_perf.sql)
- [db/migrations/migrations_stage26_12_10_notifications.sql](../../db/migrations/migrations_stage26_12_10_notifications.sql)
- [db/migrations/migrations_stage26_12_1_order_engine.sql](../../db/migrations/migrations_stage26_12_1_order_engine.sql)
- [db/migrations/migrations_stage26_12_2_allocation_sourcing.sql](../../db/migrations/migrations_stage26_12_2_allocation_sourcing.sql)
- [db/migrations/migrations_stage26_12_3_pick_pack.sql](../../db/migrations/migrations_stage26_12_3_pick_pack.sql)
- [db/migrations/migrations_stage26_12_4_shipment_manifest.sql](../../db/migrations/migrations_stage26_12_4_shipment_manifest.sql)
- [db/migrations/migrations_stage26_12_5_returns_rto_qc_refund.sql](../../db/migrations/migrations_stage26_12_5_returns_rto_qc_refund.sql)
- [db/migrations/migrations_stage26_12_foundation.sql](../../db/migrations/migrations_stage26_12_foundation.sql)
- [db/migrations/migrations_stage26_4_10_supplier_portal.sql](../../db/migrations/migrations_stage26_4_10_supplier_portal.sql)
- [db/migrations/migrations_stage26_4_11_content_assist.sql](../../db/migrations/migrations_stage26_4_11_content_assist.sql)
- [db/migrations/migrations_stage26_4_pim_maturity.sql](../../db/migrations/migrations_stage26_4_pim_maturity.sql)
- [db/migrations/migrations_stage26_5_16_robotics.sql](../../db/migrations/migrations_stage26_5_16_robotics.sql)
- [db/migrations/migrations_stage26_5_wms_enterprise.sql](../../db/migrations/migrations_stage26_5_wms_enterprise.sql)
- [db/migrations/migrations_stage26_5_wms_p2.sql](../../db/migrations/migrations_stage26_5_wms_p2.sql)
- [db/migrations/migrations_stage26_6_11_item_tax_treatment.sql](../../db/migrations/migrations_stage26_6_11_item_tax_treatment.sql)
- [db/migrations/migrations_stage26_6_5_payment_file.sql](../../db/migrations/migrations_stage26_6_5_payment_file.sql)
- [db/migrations/migrations_stage26_6_6_backdated_posting.sql](../../db/migrations/migrations_stage26_6_6_backdated_posting.sql)
- [db/migrations/migrations_stage26_6_8_cost_center_postings.sql](../../db/migrations/migrations_stage26_6_8_cost_center_postings.sql)
- [db/migrations/migrations_stage26_6_finance_tax_close.sql](../../db/migrations/migrations_stage26_6_finance_tax_close.sql)
- [db/migrations/migrations_stage26_7_4_campaign.sql](../../db/migrations/migrations_stage26_7_4_campaign.sql)
- [db/migrations/migrations_stage26_7_4b_clevertap_tables_catchup.sql](../../db/migrations/migrations_stage26_7_4b_clevertap_tables_catchup.sql)
- [db/migrations/migrations_stage26_7_5_fraud_otp.sql](../../db/migrations/migrations_stage26_7_5_fraud_otp.sql)
- [db/migrations/migrations_stage26_7_9_crm_analytics.sql](../../db/migrations/migrations_stage26_7_9_crm_analytics.sql)
- [db/migrations/migrations_stage26_7_crm_loyalty.sql](../../db/migrations/migrations_stage26_7_crm_loyalty.sql)
- [db/migrations/migrations_stage26_8_hr_payroll.sql](../../db/migrations/migrations_stage26_8_hr_payroll.sql)
- [db/migrations/migrations_stage26_8_hr_process.sql](../../db/migrations/migrations_stage26_8_hr_process.sql)
- [db/migrations/migrations_stage26_9_10_scheduling_subcontract.sql](../../db/migrations/migrations_stage26_9_10_scheduling_subcontract.sql)
- [db/migrations/migrations_stage26_9_manufacturing_mrp.sql](../../db/migrations/migrations_stage26_9_manufacturing_mrp.sql)
- [db/migrations/migrations_stage27_product_packaging.sql](../../db/migrations/migrations_stage27_product_packaging.sql)
- [db/migrations/migrations_stage28_report_column_profiles.sql](../../db/migrations/migrations_stage28_report_column_profiles.sql)
- [db/migrations/migrations_stage28_system_settings.sql](../../db/migrations/migrations_stage28_system_settings.sql)
- [db/migrations/migrations_stage28_user_theme.sql](../../db/migrations/migrations_stage28_user_theme.sql)
- [db/migrations/migrations_stage297_2_resumable_uploads.sql](../../db/migrations/migrations_stage297_2_resumable_uploads.sql)
- [db/migrations/migrations_stage297_3_task_progress.sql](../../db/migrations/migrations_stage297_3_task_progress.sql)
- [db/migrations/migrations_stage297_4_1_customer_tier_spend.sql](../../db/migrations/migrations_stage297_4_1_customer_tier_spend.sql)
- [db/migrations/migrations_stage297_4_bill_search_indexes.sql](../../db/migrations/migrations_stage297_4_bill_search_indexes.sql)
- [db/migrations/migrations_stage297_4_item_identity_search.sql](../../db/migrations/migrations_stage297_4_item_identity_search.sql)
- [db/migrations/migrations_stage297_4_list_order_indexes.sql](../../db/migrations/migrations_stage297_4_list_order_indexes.sql)
- [db/migrations/migrations_stage297_4_till_session_indexes.sql](../../db/migrations/migrations_stage297_4_till_session_indexes.sql)
- [db/migrations/migrations_stage29_8_5_reversible_terminal_statuses.sql](../../db/migrations/migrations_stage29_8_5_reversible_terminal_statuses.sql)
- [db/migrations/migrations_stage29_8_status_transition_map.sql](../../db/migrations/migrations_stage29_8_status_transition_map.sql)
- [db/migrations/migrations_stage29_gl_postings_reporting_index.sql](../../db/migrations/migrations_stage29_gl_postings_reporting_index.sql)
- [db/migrations/migrations_stage29_purchase_requisition_catalog.sql](../../db/migrations/migrations_stage29_purchase_requisition_catalog.sql)
- [db/migrations/migrations_stage30_1_2_item_tax_mandatory.sql](../../db/migrations/migrations_stage30_1_2_item_tax_mandatory.sql)
- [db/migrations/migrations_stage30_2_1_grn_location.sql](../../db/migrations/migrations_stage30_2_1_grn_location.sql)
- [db/migrations/migrations_stage30_2_2_integration_tables_catchup.sql](../../db/migrations/migrations_stage30_2_2_integration_tables_catchup.sql)
- [db/migrations/migrations_stage30_2_5_loyalty_redemption_account.sql](../../db/migrations/migrations_stage30_2_5_loyalty_redemption_account.sql)
- [db/migrations/migrations_stage30_5_3_json_line_editors.sql](../../db/migrations/migrations_stage30_5_3_json_line_editors.sql)
- [db/migrations/migrations_stage30_5_4_setup_menu_advanced.sql](../../db/migrations/migrations_stage30_5_4_setup_menu_advanced.sql)
- [db/migrations/migrations_stage30_5_5_retire_stores.sql](../../db/migrations/migrations_stage30_5_5_retire_stores.sql)
- [db/migrations/migrations_stage30_5_6_po_duplicate_field_labels.sql](../../db/migrations/migrations_stage30_5_6_po_duplicate_field_labels.sql)
- [db/migrations/migrations_stage30_6_auto_document_numbering.sql](../../db/migrations/migrations_stage30_6_auto_document_numbering.sql)
- [db/migrations/migrations_stage30_7_pos_offers.sql](../../db/migrations/migrations_stage30_7_pos_offers.sql)
- [db/migrations/migrations_stage31_1_qz_print.sql](../../db/migrations/migrations_stage31_1_qz_print.sql)
- [db/migrations/migrations_stage323_4_inventory_planning.sql](../../db/migrations/migrations_stage323_4_inventory_planning.sql)
- [db/migrations/migrations_stage324_1_stock_requests.sql](../../db/migrations/migrations_stage324_1_stock_requests.sql)
- [db/migrations/migrations_stage329_4_gl_postings_document_index.sql](../../db/migrations/migrations_stage329_4_gl_postings_document_index.sql)
- [db/migrations/migrations_stage32_5_mfa_recovery_codes.sql](../../db/migrations/migrations_stage32_5_mfa_recovery_codes.sql)
- [db/migrations/migrations_stage332_12_best_score_strategy.sql](../../db/migrations/migrations_stage332_12_best_score_strategy.sql)
- [db/migrations/migrations_stage332_16_store_pickup_fields.sql](../../db/migrations/migrations_stage332_16_store_pickup_fields.sql)
- [db/migrations/migrations_stage337_2_oms_shipping_series.sql](../../db/migrations/migrations_stage337_2_oms_shipping_series.sql)
- [db/migrations/migrations_stage340_10_tally_opening.sql](../../db/migrations/migrations_stage340_10_tally_opening.sql)
- [db/migrations/migrations_stage340_12_payment_run_approval.sql](../../db/migrations/migrations_stage340_12_payment_run_approval.sql)
- [db/migrations/migrations_stage340_14_accounting_exceptions.sql](../../db/migrations/migrations_stage340_14_accounting_exceptions.sql)
- [db/migrations/migrations_stage340_16_posting_splits.sql](../../db/migrations/migrations_stage340_16_posting_splits.sql)
- [db/migrations/migrations_stage340_17_stock_in_transit.sql](../../db/migrations/migrations_stage340_17_stock_in_transit.sql)
- [db/migrations/migrations_stage340_18_close_rules_snapshot_scoped_reopen.sql](../../db/migrations/migrations_stage340_18_close_rules_snapshot_scoped_reopen.sql)
- [db/migrations/migrations_stage340_19_customer_write_off.sql](../../db/migrations/migrations_stage340_19_customer_write_off.sql)
- [db/migrations/migrations_stage340_20_grni_account.sql](../../db/migrations/migrations_stage340_20_grni_account.sql)
- [db/migrations/migrations_stage340_4_month_close_request.sql](../../db/migrations/migrations_stage340_4_month_close_request.sql)
- [db/migrations/migrations_stage340_5_bank_line_entry.sql](../../db/migrations/migrations_stage340_5_bank_line_entry.sql)
- [db/migrations/migrations_stage340_8_tds_deposits_and_returns.sql](../../db/migrations/migrations_stage340_8_tds_deposits_and_returns.sql)
- [db/migrations/migrations_stage346_9_pos_bill_cancel_approval.sql](../../db/migrations/migrations_stage346_9_pos_bill_cancel_approval.sql)
- [db/migrations/migrations_stage34_1_competitor_price.sql](../../db/migrations/migrations_stage34_1_competitor_price.sql)
- [db/migrations/migrations_stage34_3_undercut_alert.sql](../../db/migrations/migrations_stage34_3_undercut_alert.sql)
- [db/migrations/migrations_stage34_4_myntra_harvest_fields.sql](../../db/migrations/migrations_stage34_4_myntra_harvest_fields.sql)
- [db/migrations/migrations_stage35_2_oms_console.sql](../../db/migrations/migrations_stage35_2_oms_console.sql)
- [db/migrations/migrations_stage35_3_7_reservation_attribution.sql](../../db/migrations/migrations_stage35_3_7_reservation_attribution.sql)
- [db/migrations/migrations_stage35_4_shipping_package.sql](../../db/migrations/migrations_stage35_4_shipping_package.sql)
- [db/migrations/migrations_stage35_5_courier_integration.sql](../../db/migrations/migrations_stage35_5_courier_integration.sql)
- [db/migrations/migrations_stage35_6_channel_breadth.sql](../../db/migrations/migrations_stage35_6_channel_breadth.sql)
- [db/migrations/migrations_stage35_7_bundles_kits.sql](../../db/migrations/migrations_stage35_7_bundles_kits.sql)
- [db/migrations/migrations_stage35_8_settlement_reconciliation.sql](../../db/migrations/migrations_stage35_8_settlement_reconciliation.sql)
- [db/migrations/migrations_stage368_1_category_barcode_length.sql](../../db/migrations/migrations_stage368_1_category_barcode_length.sql)
- [db/migrations/migrations_stage368_2_product_type_barcode_length.sql](../../db/migrations/migrations_stage368_2_product_type_barcode_length.sql)
- [db/migrations/migrations_stage36_1_product_groups.sql](../../db/migrations/migrations_stage36_1_product_groups.sql)
- [db/migrations/migrations_stage36_2_pim_tasks.sql](../../db/migrations/migrations_stage36_2_pim_tasks.sql)
- [db/migrations/migrations_stage36_3_import_depth.sql](../../db/migrations/migrations_stage36_3_import_depth.sql)
- [db/migrations/migrations_stage36_4_export_syndication.sql](../../db/migrations/migrations_stage36_4_export_syndication.sql)
- [db/migrations/migrations_stage36_5_transform_rules.sql](../../db/migrations/migrations_stage36_5_transform_rules.sql)
- [db/migrations/migrations_stage36_6_dam_depth.sql](../../db/migrations/migrations_stage36_6_dam_depth.sql)
- [db/migrations/migrations_stage36_7_enrichment_quality.sql](../../db/migrations/migrations_stage36_7_enrichment_quality.sql)
- [db/migrations/migrations_stage370_18_addons.sql](../../db/migrations/migrations_stage370_18_addons.sql)
- [db/migrations/migrations_stage370_20_addon_notes.sql](../../db/migrations/migrations_stage370_20_addon_notes.sql)
- [db/migrations/migrations_stage370_7_saved_views_per_role.sql](../../db/migrations/migrations_stage370_7_saved_views_per_role.sql)
- [db/migrations/migrations_stage37_10_planning_depth.sql](../../db/migrations/migrations_stage37_10_planning_depth.sql)
- [db/migrations/migrations_stage37_11_dashboards.sql](../../db/migrations/migrations_stage37_11_dashboards.sql)
- [db/migrations/migrations_stage37_1_2_multicurrency_documents.sql](../../db/migrations/migrations_stage37_1_2_multicurrency_documents.sql)
- [db/migrations/migrations_stage37_1_currency_foundation.sql](../../db/migrations/migrations_stage37_1_currency_foundation.sql)
- [db/migrations/migrations_stage37_1_fx_revaluation.sql](../../db/migrations/migrations_stage37_1_fx_revaluation.sql)
- [db/migrations/migrations_stage37_2_multi_entity_intercompany.sql](../../db/migrations/migrations_stage37_2_multi_entity_intercompany.sql)
- [db/migrations/migrations_stage37_3_costing_valuation.sql](../../db/migrations/migrations_stage37_3_costing_valuation.sql)
- [db/migrations/migrations_stage37_4_budgeting_credit_dunning.sql](../../db/migrations/migrations_stage37_4_budgeting_credit_dunning.sql)
- [db/migrations/migrations_stage37_6_deferred_prepaid_recurring_pricelist.sql](../../db/migrations/migrations_stage37_6_deferred_prepaid_recurring_pricelist.sql)
- [db/migrations/migrations_stage37_7_projects_job_costing.sql](../../db/migrations/migrations_stage37_7_projects_job_costing.sql)
- [db/migrations/migrations_stage37_8_service_management.sql](../../db/migrations/migrations_stage37_8_service_management.sql)
- [db/migrations/migrations_stage37_9_quality_maintenance.sql](../../db/migrations/migrations_stage37_9_quality_maintenance.sql)
- [db/migrations/migrations_stage389_2_location_region.sql](../../db/migrations/migrations_stage389_2_location_region.sql)
- [db/migrations/migrations_stage38_2_api_credentials.sql](../../db/migrations/migrations_stage38_2_api_credentials.sql)
- [db/migrations/migrations_stage38_2_oauth_client_credentials.sql](../../db/migrations/migrations_stage38_2_oauth_client_credentials.sql)
- [db/migrations/migrations_stage38_3_5_9_public_api_spine.sql](../../db/migrations/migrations_stage38_3_5_9_public_api_spine.sql)
- [db/migrations/migrations_stage38_4_webhook_subscriptions.sql](../../db/migrations/migrations_stage38_4_webhook_subscriptions.sql)
- [db/migrations/migrations_stage38_6_async_job_runner.sql](../../db/migrations/migrations_stage38_6_async_job_runner.sql)
- [db/migrations/migrations_stage38_7_sandbox_tenants.sql](../../db/migrations/migrations_stage38_7_sandbox_tenants.sql)
- [db/migrations/migrations_stage397_4_coupon_on_purchase.sql](../../db/migrations/migrations_stage397_4_coupon_on_purchase.sql)
- [db/migrations/migrations_stage397_5_referral_coupons.sql](../../db/migrations/migrations_stage397_5_referral_coupons.sql)
- [db/migrations/migrations_stage39_9_help_feedback.sql](../../db/migrations/migrations_stage39_9_help_feedback.sql)
- [db/migrations/migrations_stage402_11_channel_stock_sent.sql](../../db/migrations/migrations_stage402_11_channel_stock_sent.sql)
- [db/migrations/migrations_stage402_2_channel_price.sql](../../db/migrations/migrations_stage402_2_channel_price.sql)
- [db/migrations/migrations_stage402_9_channel_fba_location.sql](../../db/migrations/migrations_stage402_9_channel_fba_location.sql)
- [db/migrations/migrations_stage403_11_store_credit_otp.sql](../../db/migrations/migrations_stage403_11_store_credit_otp.sql)
- [db/migrations/migrations_stage403_1_voucher_rules.sql](../../db/migrations/migrations_stage403_1_voucher_rules.sql)
- [db/migrations/migrations_stage403_7_gift_card_breakage.sql](../../db/migrations/migrations_stage403_7_gift_card_breakage.sql)
- [db/migrations/migrations_stage405_4_online_stock_switch.sql](../../db/migrations/migrations_stage405_4_online_stock_switch.sql)
- [db/migrations/migrations_stage406_2_audit_every_record_change.sql](../../db/migrations/migrations_stage406_2_audit_every_record_change.sql)
- [db/migrations/migrations_stage407_3_table_size_history.sql](../../db/migrations/migrations_stage407_3_table_size_history.sql)
- [db/migrations/migrations_stage40_10_qz_po_print.sql](../../db/migrations/migrations_stage40_10_qz_po_print.sql)
- [db/migrations/migrations_stage40_1_po_line_items.sql](../../db/migrations/migrations_stage40_1_po_line_items.sql)
- [db/migrations/migrations_stage40_3_super_admin_role.sql](../../db/migrations/migrations_stage40_3_super_admin_role.sql)
- [db/migrations/migrations_stage413_2_ai_photo_status.sql](../../db/migrations/migrations_stage413_2_ai_photo_status.sql)
- [db/migrations/migrations_stage419_8_migrated_voucher.sql](../../db/migrations/migrations_stage419_8_migrated_voucher.sql)
- [db/migrations/migrations_stage41_country_phone_setup.sql](../../db/migrations/migrations_stage41_country_phone_setup.sql)
- [db/migrations/migrations_stage424_6_schedule_run_time.sql](../../db/migrations/migrations_stage424_6_schedule_run_time.sql)
- [db/migrations/migrations_stage42_1_10_uom.sql](../../db/migrations/migrations_stage42_1_10_uom.sql)
- [db/migrations/migrations_stage42_1_7_lottable.sql](../../db/migrations/migrations_stage42_1_7_lottable.sql)
- [db/migrations/migrations_stage42_1_8_serial.sql](../../db/migrations/migrations_stage42_1_8_serial.sql)
- [db/migrations/migrations_stage42_1_traceability.sql](../../db/migrations/migrations_stage42_1_traceability.sql)
- [db/migrations/migrations_stage42_2_1_warehouse_task.sql](../../db/migrations/migrations_stage42_2_1_warehouse_task.sql)
- [db/migrations/migrations_stage42_2_4_task_dispatch_strategy.sql](../../db/migrations/migrations_stage42_2_4_task_dispatch_strategy.sql)
- [db/migrations/migrations_stage42_2_5_zone.sql](../../db/migrations/migrations_stage42_2_5_zone.sql)
- [db/migrations/migrations_stage42_2_6_bin_capacity.sql](../../db/migrations/migrations_stage42_2_6_bin_capacity.sql)
- [db/migrations/migrations_stage42_2_7_putaway_strategy.sql](../../db/migrations/migrations_stage42_2_7_putaway_strategy.sql)
- [db/migrations/migrations_stage42_2_8_allocation_strategy.sql](../../db/migrations/migrations_stage42_2_8_allocation_strategy.sql)
- [db/migrations/migrations_stage42_2_9_exception_codes.sql](../../db/migrations/migrations_stage42_2_9_exception_codes.sql)
- [db/migrations/migrations_stage42_3_1_dockdoor.sql](../../db/migrations/migrations_stage42_3_1_dockdoor.sql)
- [db/migrations/migrations_stage42_3_2_appointment.sql](../../db/migrations/migrations_stage42_3_2_appointment.sql)
- [db/migrations/migrations_stage42_3_4_yard.sql](../../db/migrations/migrations_stage42_3_4_yard.sql)
- [db/migrations/migrations_stage42_3_5_holdcode.sql](../../db/migrations/migrations_stage42_3_5_holdcode.sql)
- [db/migrations/migrations_stage42_3_6_receipt_validation_rule.sql](../../db/migrations/migrations_stage42_3_6_receipt_validation_rule.sql)
- [db/migrations/migrations_stage42_3_7_catch_weight.sql](../../db/migrations/migrations_stage42_3_7_catch_weight.sql)
- [db/migrations/migrations_stage42_3_8_crossdock_plan.sql](../../db/migrations/migrations_stage42_3_8_crossdock_plan.sql)
- [db/migrations/migrations_stage42_3_9_compliance_fields.sql](../../db/migrations/migrations_stage42_3_9_compliance_fields.sql)
- [db/migrations/migrations_stage42_4_10_preship.sql](../../db/migrations/migrations_stage42_4_10_preship.sql)
- [db/migrations/migrations_stage42_4_11_vas.sql](../../db/migrations/migrations_stage42_4_11_vas.sql)
- [db/migrations/migrations_stage42_4_1_wave.sql](../../db/migrations/migrations_stage42_4_1_wave.sql)
- [db/migrations/migrations_stage42_4_3_sortation.sql](../../db/migrations/migrations_stage42_4_3_sortation.sql)
- [db/migrations/migrations_stage42_4_4_cartonization_v2.sql](../../db/migrations/migrations_stage42_4_4_cartonization_v2.sql)
- [db/migrations/migrations_stage42_4_5_packstation.sql](../../db/migrations/migrations_stage42_4_5_packstation.sql)
- [db/migrations/migrations_stage42_4_6_packing_validation.sql](../../db/migrations/migrations_stage42_4_6_packing_validation.sql)
- [db/migrations/migrations_stage42_4_8_loading.sql](../../db/migrations/migrations_stage42_4_8_loading.sql)
- [db/migrations/migrations_stage42_5_5_owner_segregation.sql](../../db/migrations/migrations_stage42_5_5_owner_segregation.sql)
- [db/migrations/migrations_stage42_5_inventory_control_depth.sql](../../db/migrations/migrations_stage42_5_inventory_control_depth.sql)
- [db/migrations/migrations_stage42_6_labour_billing_depth.sql](../../db/migrations/migrations_stage42_6_labour_billing_depth.sql)
- [db/migrations/migrations_stage44_tenant_host_slug.sql](../../db/migrations/migrations_stage44_tenant_host_slug.sql)
- [db/migrations/migrations_stage45_money_paise.sql](../../db/migrations/migrations_stage45_money_paise.sql)
- [db/migrations/migrations_stage472_8_cycle_count_reason_category.sql](../../db/migrations/migrations_stage472_8_cycle_count_reason_category.sql)
- [db/migrations/migrations_stage474_7_ask_words.sql](../../db/migrations/migrations_stage474_7_ask_words.sql)
- [db/migrations/migrations_stage474_8_purchase_jobs.sql](../../db/migrations/migrations_stage474_8_purchase_jobs.sql)
- [db/migrations/migrations_stage47_10_master_search_trgm.sql](../../db/migrations/migrations_stage47_10_master_search_trgm.sql)
- [db/migrations/migrations_stage47_11_7_hook_api_version.sql](../../db/migrations/migrations_stage47_11_7_hook_api_version.sql)
- [db/migrations/migrations_stage47_11_8a_courier_booking_guard.sql](../../db/migrations/migrations_stage47_11_8a_courier_booking_guard.sql)
- [db/migrations/migrations_stage47_12_4_setup_step_history.sql](../../db/migrations/migrations_stage47_12_4_setup_step_history.sql)
- [db/migrations/migrations_stage47_12_6_sandbox_rehearsal.sql](../../db/migrations/migrations_stage47_12_6_sandbox_rehearsal.sql)
- [db/migrations/migrations_stage47_12_golive.sql](../../db/migrations/migrations_stage47_12_golive.sql)
- [db/migrations/migrations_stage47_13_1_import_staging.sql](../../db/migrations/migrations_stage47_13_1_import_staging.sql)
- [db/migrations/migrations_stage47_13_4_stewardship.sql](../../db/migrations/migrations_stage47_13_4_stewardship.sql)
- [db/migrations/migrations_stage47_13_4b_attribute_value_market.sql](../../db/migrations/migrations_stage47_13_4b_attribute_value_market.sql)
- [db/migrations/migrations_stage47_13_5_master_merge.sql](../../db/migrations/migrations_stage47_13_5_master_merge.sql)
- [db/migrations/migrations_stage47_13_5b_master_merge_approval.sql](../../db/migrations/migrations_stage47_13_5b_master_merge_approval.sql)
- [db/migrations/migrations_stage47_13_6_declaration_packs.sql](../../db/migrations/migrations_stage47_13_6_declaration_packs.sql)
- [db/migrations/migrations_stage47_14_5_role_landing.sql](../../db/migrations/migrations_stage47_14_5_role_landing.sql)
- [db/migrations/migrations_stage47_16_3_sign_in_address.sql](../../db/migrations/migrations_stage47_16_3_sign_in_address.sql)
- [db/migrations/migrations_stage47_16_4a_edit_log_every_client.sql](../../db/migrations/migrations_stage47_16_4a_edit_log_every_client.sql)
- [db/migrations/migrations_stage47_16_4b_gl_postings_guard.sql](../../db/migrations/migrations_stage47_16_4b_gl_postings_guard.sql)
- [db/migrations/migrations_stage47_16_4c_audit_retention_floor.sql](../../db/migrations/migrations_stage47_16_4c_audit_retention_floor.sql)
- [db/migrations/migrations_stage47_1_role_templates.sql](../../db/migrations/migrations_stage47_1_role_templates.sql)
- [db/migrations/migrations_stage47_2_server_authoritative_pricing.sql](../../db/migrations/migrations_stage47_2_server_authoritative_pricing.sql)
- [db/migrations/migrations_stage47_3_atomic_checkout.sql](../../db/migrations/migrations_stage47_3_atomic_checkout.sql)
- [db/migrations/migrations_stage47_5_single_owner_guard.sql](../../db/migrations/migrations_stage47_5_single_owner_guard.sql)
- [db/migrations/migrations_stage47_6_rf_shell.sql](../../db/migrations/migrations_stage47_6_rf_shell.sql)
- [db/migrations/migrations_stage47_7_6_audit_archive.sql](../../db/migrations/migrations_stage47_7_6_audit_archive.sql)
- [db/migrations/migrations_stage47_7_audit_evidence.sql](../../db/migrations/migrations_stage47_7_audit_evidence.sql)
- [db/migrations/migrations_stage481_1c_ai_photo_attempts.sql](../../db/migrations/migrations_stage481_1c_ai_photo_attempts.sql)
- [db/migrations/migrations_stage486_11_first_touch.sql](../../db/migrations/migrations_stage486_11_first_touch.sql)
- [db/migrations/migrations_stage486_1_meta_ads.sql](../../db/migrations/migrations_stage486_1_meta_ads.sql)
- [db/migrations/migrations_stage486_4_meta_leads.sql](../../db/migrations/migrations_stage486_4_meta_leads.sql)
- [db/migrations/migrations_stage49_10_6b_client_data_removal.sql](../../db/migrations/migrations_stage49_10_6b_client_data_removal.sql)
- [db/migrations/migrations_stage49_11_2_audit_source_device.sql](../../db/migrations/migrations_stage49_11_2_audit_source_device.sql)
- [db/migrations/migrations_stage49_11_6_12_5_security_export_notify.sql](../../db/migrations/migrations_stage49_11_6_12_5_security_export_notify.sql)
- [db/migrations/migrations_stage49_11_6b_export_backfill.sql](../../db/migrations/migrations_stage49_11_6b_export_backfill.sql)
- [db/migrations/migrations_stage49_11_7_privileged_sessions.sql](../../db/migrations/migrations_stage49_11_7_privileged_sessions.sql)
- [db/migrations/migrations_stage49_1_5_tenant_lifecycle.sql](../../db/migrations/migrations_stage49_1_5_tenant_lifecycle.sql)
- [db/migrations/migrations_stage49_2_1_identity_lifecycle.sql](../../db/migrations/migrations_stage49_2_1_identity_lifecycle.sql)
- [db/migrations/migrations_stage49_2_1b_access_review.sql](../../db/migrations/migrations_stage49_2_1b_access_review.sql)
- [db/migrations/migrations_stage49_2_1c_access_change_request.sql](../../db/migrations/migrations_stage49_2_1c_access_change_request.sql)
- [db/migrations/migrations_stage49_2_1d_access_change_request_every_client.sql](../../db/migrations/migrations_stage49_2_1d_access_change_request_every_client.sql)
- [db/migrations/migrations_stage49_2_2_password_hardening.sql](../../db/migrations/migrations_stage49_2_2_password_hardening.sql)
- [db/migrations/migrations_stage49_2_3_passkeys.sql](../../db/migrations/migrations_stage49_2_3_passkeys.sql)
- [db/migrations/migrations_stage49_2_4_admin_password_reset.sql](../../db/migrations/migrations_stage49_2_4_admin_password_reset.sql)
- [db/migrations/migrations_stage49_3_6_role_grant_changes.sql](../../db/migrations/migrations_stage49_3_6_role_grant_changes.sql)
- [db/migrations/migrations_stage49_3_6b_store_access_changes.sql](../../db/migrations/migrations_stage49_3_6b_store_access_changes.sql)
- [db/migrations/migrations_stage49_5_3_strict_transitions_approval_wms_service.sql](../../db/migrations/migrations_stage49_5_3_strict_transitions_approval_wms_service.sql)
- [db/migrations/migrations_stage49_5_5_reconciliation_exceptions.sql](../../db/migrations/migrations_stage49_5_5_reconciliation_exceptions.sql)
- [db/migrations/migrations_stage49_5_6a_offline_sale_validation.sql](../../db/migrations/migrations_stage49_5_6a_offline_sale_validation.sql)
- [db/migrations/migrations_stage49_6_8_privacy_correction_values.sql](../../db/migrations/migrations_stage49_6_8_privacy_correction_values.sql)
- [db/migrations/migrations_stage49_6_privacy_rights.sql](../../db/migrations/migrations_stage49_6_privacy_rights.sql)
- [db/migrations/migrations_stage49_7_5_migration_checksums.sql](../../db/migrations/migrations_stage49_7_5_migration_checksums.sql)
- [db/migrations/migrations_stage49_7_5b_checksum_renormalize.sql](../../db/migrations/migrations_stage49_7_5b_checksum_renormalize.sql)
- [db/migrations/migrations_stage49_8_5_channel_credential_active.sql](../../db/migrations/migrations_stage49_8_5_channel_credential_active.sql)
- [db/migrations/migrations_stage49_8_5_credential_metadata.sql](../../db/migrations/migrations_stage49_8_5_credential_metadata.sql)
- [db/migrations/migrations_stage49_8_6_job_actor.sql](../../db/migrations/migrations_stage49_8_6_job_actor.sql)
- [db/migrations/migrations_stage500_3_pim_products.sql](../../db/migrations/migrations_stage500_3_pim_products.sql)
- [db/migrations/migrations_stage502_1_audit_hides_secrets.sql](../../db/migrations/migrations_stage502_1_audit_hides_secrets.sql)
- [db/migrations/migrations_stage509_1_print_profile_4x6_paper.sql](../../db/migrations/migrations_stage509_1_print_profile_4x6_paper.sql)
- [db/migrations/migrations_stage50_12_saas_subscriptions.sql](../../db/migrations/migrations_stage50_12_saas_subscriptions.sql)
- [db/migrations/migrations_stage50_12_saas_tax_invoice.sql](../../db/migrations/migrations_stage50_12_saas_tax_invoice.sql)
- [db/migrations/migrations_stage50_14_document_recency_index.sql](../../db/migrations/migrations_stage50_14_document_recency_index.sql)
- [db/migrations/migrations_stage50_15_bld053_audit_sig_key.sql](../../db/migrations/migrations_stage50_15_bld053_audit_sig_key.sql)
- [db/migrations/migrations_stage50_15_correlation_trace.sql](../../db/migrations/migrations_stage50_15_correlation_trace.sql)
- [db/migrations/migrations_stage51_3_industry_lock.sql](../../db/migrations/migrations_stage51_3_industry_lock.sql)
- [db/migrations/migrations_stage51_4_vendor_item_numbering.sql](../../db/migrations/migrations_stage51_4_vendor_item_numbering.sql)
- [db/migrations/migrations_stage51_5_design_numbering.sql](../../db/migrations/migrations_stage51_5_design_numbering.sql)
- [db/migrations/migrations_stage52_9_sticker_print_batch.sql](../../db/migrations/migrations_stage52_9_sticker_print_batch.sql)
- [db/migrations/migrations_stage52_sticker_templates.sql](../../db/migrations/migrations_stage52_sticker_templates.sql)
- [db/migrations/migrations_stage53_18_location_sellable_all_tenants.sql](../../db/migrations/migrations_stage53_18_location_sellable_all_tenants.sql)
- [db/migrations/migrations_stage53_1_location_sellable.sql](../../db/migrations/migrations_stage53_1_location_sellable.sql)
- [db/migrations/migrations_stage556_16_rates_include_gst.sql](../../db/migrations/migrations_stage556_16_rates_include_gst.sql)
- [db/migrations/migrations_stage556_17_workflow_actions.sql](../../db/migrations/migrations_stage556_17_workflow_actions.sql)
- [db/migrations/migrations_stage556_5_value_rules.sql](../../db/migrations/migrations_stage556_5_value_rules.sql)
- [db/migrations/migrations_stage556_6_workflows.sql](../../db/migrations/migrations_stage556_6_workflows.sql)
- [db/migrations/migrations_stage556_7_make_and_bill.sql](../../db/migrations/migrations_stage556_7_make_and_bill.sql)
- [db/migrations/migrations_stage55_0f_bundle_component_columns.sql](../../db/migrations/migrations_stage55_0f_bundle_component_columns.sql)
- [db/migrations/migrations_stage55_11_import_owner_resume.sql](../../db/migrations/migrations_stage55_11_import_owner_resume.sql)
- [db/migrations/migrations_stage55_11_media_rule_exception.sql](../../db/migrations/migrations_stage55_11_media_rule_exception.sql)
- [db/migrations/migrations_stage55_13_quality_maintenance.sql](../../db/migrations/migrations_stage55_13_quality_maintenance.sql)
- [db/migrations/migrations_stage55_17a_marketing_consent.sql](../../db/migrations/migrations_stage55_17a_marketing_consent.sql)
- [db/migrations/migrations_stage55_19_sticker_print_request_key.sql](../../db/migrations/migrations_stage55_19_sticker_print_request_key.sql)
- [db/migrations/migrations_stage563_1_city_master.sql](../../db/migrations/migrations_stage563_1_city_master.sql)
- [db/migrations/migrations_stage56_9_backup_runs.sql](../../db/migrations/migrations_stage56_9_backup_runs.sql)
- [db/migrations/migrations_stage572_1_sticker_print_outcome.sql](../../db/migrations/migrations_stage572_1_sticker_print_outcome.sql)
- [db/migrations/migrations_stage573_1_template_formulas.sql](../../db/migrations/migrations_stage573_1_template_formulas.sql)
- [db/migrations/migrations_stage575_3_item_cost_rounding.sql](../../db/migrations/migrations_stage575_3_item_cost_rounding.sql)
- [db/migrations/migrations_stage577_1_task_module.sql](../../db/migrations/migrations_stage577_1_task_module.sql)
- [db/migrations/migrations_stage578_13_outbox_claim.sql](../../db/migrations/migrations_stage578_13_outbox_claim.sql)
- [db/migrations/migrations_stage57_15_purchase_return.sql](../../db/migrations/migrations_stage57_15_purchase_return.sql)
- [db/migrations/migrations_stage57_8_fixed_asset_items.sql](../../db/migrations/migrations_stage57_8_fixed_asset_items.sql)
- [db/migrations/migrations_stage57_cashier_location_read.sql](../../db/migrations/migrations_stage57_cashier_location_read.sql)
- [db/migrations/migrations_stage57_credit_note_customer_link.sql](../../db/migrations/migrations_stage57_credit_note_customer_link.sql)
- [db/migrations/migrations_stage57_offer_group_targeting.sql](../../db/migrations/migrations_stage57_offer_group_targeting.sql)
- [db/migrations/migrations_stage57_offer_scope_value_label.sql](../../db/migrations/migrations_stage57_offer_scope_value_label.sql)
- [db/migrations/migrations_stage57_qa_round.sql](../../db/migrations/migrations_stage57_qa_round.sql)
- [db/migrations/migrations_stage589_1_print_agent_version.sql](../../db/migrations/migrations_stage589_1_print_agent_version.sql)
- [db/migrations/migrations_stage59_1_bin_allocation.sql](../../db/migrations/migrations_stage59_1_bin_allocation.sql)
- [db/migrations/migrations_stage59_2_order_owner.sql](../../db/migrations/migrations_stage59_2_order_owner.sql)
- [db/migrations/migrations_stage59_4_owner_movements.sql](../../db/migrations/migrations_stage59_4_owner_movements.sql)
- [db/migrations/migrations_stage604_3_own_design_no.sql](../../db/migrations/migrations_stage604_3_own_design_no.sql)
- [db/migrations/migrations_stage60_1_number_series.sql](../../db/migrations/migrations_stage60_1_number_series.sql)
- [db/migrations/migrations_stage60_2_store_identity.sql](../../db/migrations/migrations_stage60_2_store_identity.sql)
- [db/migrations/migrations_stage60_3_item_types.sql](../../db/migrations/migrations_stage60_3_item_types.sql)
- [db/migrations/migrations_stage60_5_name_labels.sql](../../db/migrations/migrations_stage60_5_name_labels.sql)
- [db/migrations/migrations_stage617_3_role_access.sql](../../db/migrations/migrations_stage617_3_role_access.sql)
- [db/migrations/migrations_stage618_1_company_use_po.sql](../../db/migrations/migrations_stage618_1_company_use_po.sql)
- [db/migrations/migrations_stage618_2_requisition_type.sql](../../db/migrations/migrations_stage618_2_requisition_type.sql)
- [db/migrations/migrations_stage61_1_grn_batch.sql](../../db/migrations/migrations_stage61_1_grn_batch.sql)
- [db/migrations/migrations_stage61_6_grn_batch_rules.sql](../../db/migrations/migrations_stage61_6_grn_batch_rules.sql)
- [db/migrations/migrations_stage626_1_client_billing.sql](../../db/migrations/migrations_stage626_1_client_billing.sql)
- [db/migrations/migrations_stage62_1_po_design_grn_pricing.sql](../../db/migrations/migrations_stage62_1_po_design_grn_pricing.sql)
- [db/migrations/migrations_stage639_4_sticker_print_runs.sql](../../db/migrations/migrations_stage639_4_sticker_print_runs.sql)
- [db/migrations/migrations_stage63_1_print_templates.sql](../../db/migrations/migrations_stage63_1_print_templates.sql)
- [db/migrations/migrations_stage646_10_vendor_bill_group.sql](../../db/migrations/migrations_stage646_10_vendor_bill_group.sql)
- [db/migrations/migrations_stage646_11_stock_to_own_use.sql](../../db/migrations/migrations_stage646_11_stock_to_own_use.sql)
- [db/migrations/migrations_stage646_12_asset_tags.sql](../../db/migrations/migrations_stage646_12_asset_tags.sql)
- [db/migrations/migrations_stage646_13_asset_count.sql](../../db/migrations/migrations_stage646_13_asset_count.sql)
- [db/migrations/migrations_stage646_15_asset_gst.sql](../../db/migrations/migrations_stage646_15_asset_gst.sql)
- [db/migrations/migrations_stage646_1_department_head.sql](../../db/migrations/migrations_stage646_1_department_head.sql)
- [db/migrations/migrations_stage646_3_company_use_series.sql](../../db/migrations/migrations_stage646_3_company_use_series.sql)
- [db/migrations/migrations_stage646_4_purchase_asset_department.sql](../../db/migrations/migrations_stage646_4_purchase_asset_department.sql)
- [db/migrations/migrations_stage647_6_unusual_warnings.sql](../../db/migrations/migrations_stage647_6_unusual_warnings.sql)
- [db/migrations/migrations_stage648_5_guide_learning.sql](../../db/migrations/migrations_stage648_5_guide_learning.sql)
- [db/migrations/migrations_stage648_9_guide_words.sql](../../db/migrations/migrations_stage648_9_guide_words.sql)
- [db/migrations/migrations_stage655_2_signin_unlocked_at.sql](../../db/migrations/migrations_stage655_2_signin_unlocked_at.sql)
- [db/migrations/migrations_stage65_3_item_names.sql](../../db/migrations/migrations_stage65_3_item_names.sql)
- [db/migrations/migrations_stage65_6_client_trial.sql](../../db/migrations/migrations_stage65_6_client_trial.sql)
- [db/migrations/migrations_stage663_1_item_price_slabs.sql](../../db/migrations/migrations_stage663_1_item_price_slabs.sql)
- [db/migrations/migrations_stage663_2_coupon_offers.sql](../../db/migrations/migrations_stage663_2_coupon_offers.sql)
- [db/migrations/migrations_stage663_5_offer_combining.sql](../../db/migrations/migrations_stage663_5_offer_combining.sql)
- [db/migrations/migrations_stage663_6_offer_approval.sql](../../db/migrations/migrations_stage663_6_offer_approval.sql)
- [db/migrations/migrations_stage663_8_offer_pay_modes.sql](../../db/migrations/migrations_stage663_8_offer_pay_modes.sql)
- [db/migrations/migrations_stage663_9_offer_vendor_pays.sql](../../db/migrations/migrations_stage663_9_offer_vendor_pays.sql)
- [db/migrations/migrations_stage666_1_report_alerts.sql](../../db/migrations/migrations_stage666_1_report_alerts.sql)
- [db/migrations/migrations_stage672_1_company_item.sql](../../db/migrations/migrations_stage672_1_company_item.sql)
- [db/migrations/migrations_stage67_2_idle_timeout_12h.sql](../../db/migrations/migrations_stage67_2_idle_timeout_12h.sql)
- [db/migrations/migrations_stage70_1_sticker_template_rules.sql](../../db/migrations/migrations_stage70_1_sticker_template_rules.sql)
- [db/migrations/migrations_stage71_1_print_formats.sql](../../db/migrations/migrations_stage71_1_print_formats.sql)
- [db/migrations/migrations_stage72_1_item_policy.sql](../../db/migrations/migrations_stage72_1_item_policy.sql)
- [db/migrations/migrations_stage72_3_backflush_rules.sql](../../db/migrations/migrations_stage72_3_backflush_rules.sql)
- [db/migrations/migrations_stage72_6_consumption_entry.sql](../../db/migrations/migrations_stage72_6_consumption_entry.sql)
- [db/migrations/migrations_stage72_8_stored_value.sql](../../db/migrations/migrations_stage72_8_stored_value.sql)
- [db/migrations/migrations_stage72_8_stored_value_purge_47_16_4g.sql](../../db/migrations/migrations_stage72_8_stored_value_purge_47_16_4g.sql)
- [db/migrations/migrations_stage73_1_10_period_close_tasks.sql](../../db/migrations/migrations_stage73_1_10_period_close_tasks.sql)
- [db/migrations/migrations_stage73_1_4_redemption_controls.sql](../../db/migrations/migrations_stage73_1_4_redemption_controls.sql)
- [db/migrations/migrations_stage73_1_7_transfer_lifecycle.sql](../../db/migrations/migrations_stage73_1_7_transfer_lifecycle.sql)
- [db/migrations/migrations_stage73_1_9_gl_posting_attribution.sql](../../db/migrations/migrations_stage73_1_9_gl_posting_attribution.sql)
- [db/migrations/migrations_stage73_2_10_voucher_till.sql](../../db/migrations/migrations_stage73_2_10_voucher_till.sql)
- [db/migrations/migrations_stage73_2_11_loyalty_admin.sql](../../db/migrations/migrations_stage73_2_11_loyalty_admin.sql)
- [db/migrations/migrations_stage73_2_13_notification_delivery.sql](../../db/migrations/migrations_stage73_2_13_notification_delivery.sql)
- [db/migrations/migrations_stage73_2_16_bank_reconciliation_exceptions.sql](../../db/migrations/migrations_stage73_2_16_bank_reconciliation_exceptions.sql)
- [db/migrations/migrations_stage73_2_18_supply_proposals.sql](../../db/migrations/migrations_stage73_2_18_supply_proposals.sql)
- [db/migrations/migrations_stage73_2_1_rfq_lines_invitations.sql](../../db/migrations/migrations_stage73_2_1_rfq_lines_invitations.sql)
- [db/migrations/migrations_stage73_2_2_comparable_quotes.sql](../../db/migrations/migrations_stage73_2_2_comparable_quotes.sql)
- [db/migrations/migrations_stage73_2_3_award_to_po.sql](../../db/migrations/migrations_stage73_2_3_award_to_po.sql)
- [db/migrations/migrations_stage73_2_5_held_bills.sql](../../db/migrations/migrations_stage73_2_5_held_bills.sql)
- [db/migrations/migrations_stage73_2_6_exchange_credit.sql](../../db/migrations/migrations_stage73_2_6_exchange_credit.sql)
- [db/migrations/migrations_stage73_2_7_till_cash_movements.sql](../../db/migrations/migrations_stage73_2_7_till_cash_movements.sql)
- [db/migrations/migrations_stage73_2_8_sale_edit_history.sql](../../db/migrations/migrations_stage73_2_8_sale_edit_history.sql)
- [db/migrations/migrations_stage73_2_9_customer_reference.sql](../../db/migrations/migrations_stage73_2_9_customer_reference.sql)
- [db/migrations/migrations_stage73_55_15_expense_receipt_reference.sql](../../db/migrations/migrations_stage73_55_15_expense_receipt_reference.sql)
- [db/migrations/migrations_stage73_55_15b_attachments.sql](../../db/migrations/migrations_stage73_55_15b_attachments.sql)
- [db/migrations/migrations_stage73_55_16_asset_depreciation.sql](../../db/migrations/migrations_stage73_55_16_asset_depreciation.sql)
- [db/migrations/migrations_stage74_0_1_job_worker_received_on.sql](../../db/migrations/migrations_stage74_0_1_job_worker_received_on.sql)
- [db/migrations/migrations_stage74_1_1_reason_codes.sql](../../db/migrations/migrations_stage74_1_1_reason_codes.sql)
- [db/migrations/migrations_stage74_1_1b_reason_code_module.sql](../../db/migrations/migrations_stage74_1_1b_reason_code_module.sql)
- [db/migrations/migrations_stage74_1_1c_reason_code_governance.sql](../../db/migrations/migrations_stage74_1_1c_reason_code_governance.sql)
- [db/migrations/migrations_stage74_1_1d_transfer_loss_hold.sql](../../db/migrations/migrations_stage74_1_1d_transfer_loss_hold.sql)
- [db/migrations/migrations_stage74_1_3_posting_profiles.sql](../../db/migrations/migrations_stage74_1_3_posting_profiles.sql)
- [db/migrations/migrations_stage74_2_3_adjustment_loss_class.sql](../../db/migrations/migrations_stage74_2_3_adjustment_loss_class.sql)
- [db/migrations/migrations_stage75_1_offsite_backup.sql](../../db/migrations/migrations_stage75_1_offsite_backup.sql)
- [db/migrations/migrations_stage75_2_einvoice.sql](../../db/migrations/migrations_stage75_2_einvoice.sql)
- [db/migrations/migrations_stage75_2_irp_evidence_47_16_4f.sql](../../db/migrations/migrations_stage75_2_irp_evidence_47_16_4f.sql)
- [db/migrations/migrations_stage76_10_pos_till_series.sql](../../db/migrations/migrations_stage76_10_pos_till_series.sql)
- [db/migrations/migrations_stage76_11_engine_document_series.sql](../../db/migrations/migrations_stage76_11_engine_document_series.sql)
- [db/migrations/migrations_stage76_12_planned_document_series.sql](../../db/migrations/migrations_stage76_12_planned_document_series.sql)
- [db/migrations/migrations_stage76_2_states_and_address_lines.sql](../../db/migrations/migrations_stage76_2_states_and_address_lines.sql)
- [db/migrations/migrations_stage76_5_master_code_confirmed.sql](../../db/migrations/migrations_stage76_5_master_code_confirmed.sql)
- [db/migrations/migrations_stage76_9_tax_document_series.sql](../../db/migrations/migrations_stage76_9_tax_document_series.sql)
- [db/migrations/migrations_stage80_1_item_form_labels.sql](../../db/migrations/migrations_stage80_1_item_form_labels.sql)
- [db/migrations/migrations_stage81_1_attribute_library.sql](../../db/migrations/migrations_stage81_1_attribute_library.sql)
- [db/migrations/migrations_stage84_line_table_columns.sql](../../db/migrations/migrations_stage84_line_table_columns.sql)
- [db/migrations/migrations_stage85_1_store_access.sql](../../db/migrations/migrations_stage85_1_store_access.sql)
- [db/migrations/migrations_stage85_2_stock_locations.sql](../../db/migrations/migrations_stage85_2_stock_locations.sql)
- [db/migrations/migrations_stage85_3_customer_details.sql](../../db/migrations/migrations_stage85_3_customer_details.sql)
- [db/migrations/migrations_stage85_4_customer_advance.sql](../../db/migrations/migrations_stage85_4_customer_advance.sql)
- [db/migrations/migrations_stage85_5_pos_tenders_salesmen.sql](../../db/migrations/migrations_stage85_5_pos_tenders_salesmen.sql)
- [db/migrations/migrations_stage86_2_series_year_format.sql](../../db/migrations/migrations_stage86_2_series_year_format.sql)
- [db/migrations/migrations_stage86_3_item_attributes_core.sql](../../db/migrations/migrations_stage86_3_item_attributes_core.sql)
- [db/migrations/migrations_stage88_2_oms_step_access.sql](../../db/migrations/migrations_stage88_2_oms_step_access.sql)
- [db/migrations/migrations_stage88_3_oms_bill.sql](../../db/migrations/migrations_stage88_3_oms_bill.sql)
- [db/migrations/migrations_stage88_3_pending_gate.sql](../../db/migrations/migrations_stage88_3_pending_gate.sql)
- [db/migrations/migrations_stage88_5_inventory_adjustment.sql](../../db/migrations/migrations_stage88_5_inventory_adjustment.sql)
- [db/migrations/migrations_stage88_5_mrp_change.sql](../../db/migrations/migrations_stage88_5_mrp_change.sql)
- [db/migrations/migrations_stage89_1_item_master.sql](../../db/migrations/migrations_stage89_1_item_master.sql)
- [db/migrations/migrations_stage89_2_item_treatment_correction.sql](../../db/migrations/migrations_stage89_2_item_treatment_correction.sql)
- [db/migrations/migrations_stage90_6_release_notes.sql](../../db/migrations/migrations_stage90_6_release_notes.sql)
- [db/migrations/migrations_stage93_location_cost_center.sql](../../db/migrations/migrations_stage93_location_cost_center.sql)
- [db/migrations/migrations_stage94_15_round_off_account.sql](../../db/migrations/migrations_stage94_15_round_off_account.sql)
- [db/migrations/migrations_stage94_2_category_mrp_markup.sql](../../db/migrations/migrations_stage94_2_category_mrp_markup.sql)
- [db/migrations/migrations_stage94_grn_steps.sql](../../db/migrations/migrations_stage94_grn_steps.sql)
- [db/migrations/migrations_stage98_1_print_transactions.sql](../../db/migrations/migrations_stage98_1_print_transactions.sql)
- [db/migrations/migrations_stage98_3_store_email.sql](../../db/migrations/migrations_stage98_3_store_email.sql)
- [db/migrations/migrations_stage98_4_printer_choice.sql](../../db/migrations/migrations_stage98_4_printer_choice.sql)
- [db/migrations/migrations_stage99_shopify_links.sql](../../db/migrations/migrations_stage99_shopify_links.sql)
- [db/migrations/migrations_stores_master_fields.sql](../../db/migrations/migrations_stores_master_fields.sql)
- [db/migrations/migrations_stores_retire_again.sql](../../db/migrations/migrations_stores_retire_again.sql)
- [db/query_cancel.go](../../db/query_cancel.go)
- [db/statement_timeout.go](../../db/statement_timeout.go)
- [db/tenant_schema_sync.go](../../db/tenant_schema_sync.go)

</details>

#### Cross-module API Handlers

Two historical grab-bag handler files whose contents span several modules (bulk import, availability/checkout, POS sessions, trial balance, approvals, GST, the four core reports, RFQ quotes, stickers, payroll export, the PIM workbench). Kept visible as its own region rather than force-filed under one module, because that is genuinely what they are.

**Most connected symbols**

- `handleCheckout()` — [internal/server/handlers_pim_pos_finance.go](../../internal/server/handlers_pim_pos_finance.go#L554) · degree 59
- `.check()` — [internal/server/pos_bulk_bills.go](../../internal/server/pos_bulk_bills.go#L285) · degree 25
- `handlePOSBulkBillsStart()` — [internal/server/pos_bulk_bills.go](../../internal/server/pos_bulk_bills.go#L947) · degree 17
- `holdOfflineSale()` — [internal/server/handlers_pos_offline_sales.go](../../internal/server/handlers_pos_offline_sales.go#L56) · degree 17
- `pbBill` — [internal/server/pos_bulk_bills.go](../../internal/server/pos_bulk_bills.go#L63) · degree 17
- `pbJob` — [internal/server/pos_bulk_bills.go](../../internal/server/pos_bulk_bills.go#L119) · degree 17

**Wired to**

- → **Error & Message Catalog** — 120 relationships, 120 inferred
- → **Point of Sale** — 70 relationships, 65 inferred
- → **Product Information (PIM)** — 38 relationships, 37 inferred
- → **Bulk Data I/O** — 33 relationships, 32 inferred
- → **Inventory & Planning** — 24 relationships, 24 inferred
- → **Identity, RBAC & MFA** — 20 relationships, 20 inferred
- → **Logging, Alerting & Notifications** — 14 relationships, 14 inferred
- → **Approval Engine (maker-checker)** — 13 relationships, 13 inferred
- ← **Bulk Data I/O** — 6 relationships, 6 inferred
- ← **Product Information (PIM)** — 6 relationships, 6 inferred
- ← **Procurement & Vendors** — 3 relationships, 3 inferred
- ← **Extension Platform** — 2 relationships, 2 inferred
- ← **Point of Sale** — 2 relationships, 2 inferred
- ← **Device Printing (PrintBridge)** — 2 relationships, 2 inferred
- ← **Document Kernel** — 1 relationship, 1 inferred
- ← **Finance & General Ledger** — 1 relationship, 1 inferred

<details><summary>4 files</summary>

- [internal/server/handlers_pim_pos_finance.go](../../internal/server/handlers_pim_pos_finance.go)
- [internal/server/handlers_pos_offline_sales.go](../../internal/server/handlers_pos_offline_sales.go)
- [internal/server/handlers_procurement_pim2.go](../../internal/server/handlers_procurement_pim2.go)
- [internal/server/pos_bulk_bills.go](../../internal/server/pos_bulk_bills.go)

</details>

#### Security Baseline & Attack Surface

Stage 49's security program spine. security_baseline.go is the fail-fast startup validator (findings SB-001..SB-022) called from Run() next to the 20.6 UTF-8 and 24.27 seed-admin gates: it logs every configuration finding at every ENV and refuses to start on a blocking one when ENV=production, and its findings never echo the value they complain about. internal/securityscan derives the attack-surface inventory (49.1.1) and the no-bypass scan (49.1.4) from source rather than from a runtime registry, so it is imported only by its own tests and by cmd/surfacescan and adds nothing to the production binary; docs/security/attack_surface.json is the approved profile the 49.1.6 drift gate compares against. static_fileserver.go wraps the static root so a directory with no index.html 404s instead of returning a generated file listing, and (49.1.7) refuses any HTTP method but GET/HEAD so the file server itself can't be the one route in the app that answers TRACE/PUT/DELETE. cmd/edgecheck is the 49.1.7 outside-in verification tool - read-only HTTP/TCP probes run from a real external network against a deployed instance, reusable for every future release rather than a one-off manual pass. Stage 49.11-49.13: security_detection.go runs twelve detection rules over the audit log every 5 minutes (SECURITY_ALERT rows, urgent ones paged); security_posture.go is Activity Log -> Security (posture, trace by correlation id, the signed forensic evidence pack); security_emergency.go the emergency controls (sign out everywhere, export freeze); restore_verify.go the -verify-restore check; cmd/securityimpact the release gate G6b.

**Most connected symbols**

- `GetSecurityPosture()` — [engines/security_posture.go](../../engines/security_posture.go#L180) · degree 25
- `RunSecurityExport()` — [engines/security_export.go](../../engines/security_export.go#L226) · degree 25
- `SaveSecurityExport()` — [engines/security_export.go](../../engines/security_export.go#L117) · degree 21
- `configurationFindings()` — [engines/security_baseline.go](../../engines/security_baseline.go#L110) · degree 20
- `SecurityDetectionRule` — [engines/security_detection.go](../../engines/security_detection.go#L44) · degree 19
- `Surface` — [internal/securityscan/surface.go](../../internal/securityscan/surface.go#L47) · degree 18

**Wired to**

- → **Logging, Alerting & Notifications** — 60 relationships, 59 inferred
- → **Persistence & Migrations** — 52 relationships, 52 inferred
- → **Error & Message Catalog** — 43 relationships, 43 inferred
- → **Identity, RBAC & MFA** — 37 relationships, 35 inferred
- → **Event Outbox & Async Job Runner** — 30 relationships, 30 inferred
- → **Tenancy, Packaging & Settings** — 25 relationships, 25 inferred
- → **Extension Platform** — 16 relationships, 16 inferred
- → **HTTP Edge & Middleware** — 6 relationships, 6 inferred
- ← **Identity, RBAC & MFA** — 30 relationships, 30 inferred
- ← **Bulk Data I/O** — 18 relationships, 18 inferred
- ← **HTTP Edge & Middleware** — 15 relationships, 15 inferred
- ← **Tenancy, Packaging & Settings** — 13 relationships, 12 inferred
- ← **Channel Connectors** — 12 relationships, 12 inferred
- ← **Logging, Alerting & Notifications** — 12 relationships, 10 inferred
- ← **Project Documentation** — 10 relationships, 4 inferred
- ← **Product Information (PIM)** — 7 relationships, 7 inferred

<details><summary>59 files</summary>

- [SECURITY.md](../../SECURITY.md)
- [cmd/edgecheck/main.go](../../cmd/edgecheck/main.go)
- [cmd/releasemanifest/main.go](../../cmd/releasemanifest/main.go)
- [cmd/secretscan/main.go](../../cmd/secretscan/main.go)
- [cmd/securityimpact/main.go](../../cmd/securityimpact/main.go)
- [cmd/stateforecast/main.go](../../cmd/stateforecast/main.go)
- [cmd/surfacescan/main.go](../../cmd/surfacescan/main.go)
- [engines/bounded_state.go](../../engines/bounded_state.go)
- [engines/cert_expiry.go](../../engines/cert_expiry.go)
- [engines/data_classification.go](../../engines/data_classification.go)
- [engines/data_retention.go](../../engines/data_retention.go)
- [engines/inbound_webhook.go](../../engines/inbound_webhook.go)
- [engines/notification_clock.go](../../engines/notification_clock.go)
- [engines/notification_decisions.go](../../engines/notification_decisions.go)
- [engines/outbound_guard.go](../../engines/outbound_guard.go)
- [engines/privacy_rights.go](../../engines/privacy_rights.go)
- [engines/privacy_rights_staff_vendor.go](../../engines/privacy_rights_staff_vendor.go)
- [engines/privacy_rights_sweep.go](../../engines/privacy_rights_sweep.go)
- [engines/privileged_sessions.go](../../engines/privileged_sessions.go)
- [engines/request_source.go](../../engines/request_source.go)
- [engines/restore_verify.go](../../engines/restore_verify.go)
- [engines/secret_keyring.go](../../engines/secret_keyring.go)
- [engines/security_baseline.go](../../engines/security_baseline.go)
- [engines/security_detection.go](../../engines/security_detection.go)
- [engines/security_detection_abuse.go](../../engines/security_detection_abuse.go)
- [engines/security_detection_tuning.go](../../engines/security_detection_tuning.go)
- [engines/security_emergency.go](../../engines/security_emergency.go)
- [engines/security_events.go](../../engines/security_events.go)
- [engines/security_evidence_encryption.go](../../engines/security_evidence_encryption.go)
- [engines/security_export.go](../../engines/security_export.go)
- [engines/security_export_backfill.go](../../engines/security_export_backfill.go)
- [engines/security_key_folder.go](../../engines/security_key_folder.go)
- [engines/security_log_retention.go](../../engines/security_log_retention.go)
- [engines/security_posture.go](../../engines/security_posture.go)
- [engines/security_test_alert.go](../../engines/security_test_alert.go)
- [engines/state_forecast.go](../../engines/state_forecast.go)
- [engines/telemetry_redaction.go](../../engines/telemetry_redaction.go)
- [engines/tenant_masked_copy.go](../../engines/tenant_masked_copy.go)
- [engines/threshold_splitting_report.go](../../engines/threshold_splitting_report.go)
- [engines/upload_policy.go](../../engines/upload_policy.go)
- [internal/securityscan/bypass.go](../../internal/securityscan/bypass.go)
- [internal/securityscan/drift.go](../../internal/securityscan/drift.go)
- [internal/securityscan/secrets.go](../../internal/securityscan/secrets.go)
- [internal/securityscan/secrets_history.go](../../internal/securityscan/secrets_history.go)
- [internal/securityscan/sql_splice.go](../../internal/securityscan/sql_splice.go)
- [internal/securityscan/surface.go](../../internal/securityscan/surface.go)
- [internal/server/handlers_data_governance.go](../../internal/server/handlers_data_governance.go)
- [internal/server/handlers_privacy_rights.go](../../internal/server/handlers_privacy_rights.go)
- [internal/server/handlers_security_notify.go](../../internal/server/handlers_security_notify.go)
- [internal/server/handlers_security_ops.go](../../internal/server/handlers_security_ops.go)
- [internal/server/login_abuse.go](../../internal/server/login_abuse.go)
- [internal/server/security_automation_key.go](../../internal/server/security_automation_key.go)
- [internal/server/security_read_only.go](../../internal/server/security_read_only.go)
- [internal/server/static_fileserver.go](../../internal/server/static_fileserver.go)
- [internal/server/webhook_events.go](../../internal/server/webhook_events.go)
- [internal/supplychain/gate.go](../../internal/supplychain/gate.go)
- [internal/supplychain/ledger.go](../../internal/supplychain/ledger.go)
- [internal/supplychain/manifest.go](../../internal/supplychain/manifest.go)
- [internal/supplychain/vendored.go](../../internal/supplychain/vendored.go)

</details>

### Functional Lobes — Business Operations

*The specialised areas. Each one owns a domain and can be licensed on its own.*

#### Finance & General Ledger

Balanced double-entry posting (PostDoubleEntry), chart of accounts, journal vouchers and recurring templates, accounting-period close, cost centres, bank reconciliation, payment proposals and payment files, sales/vendor invoices, debit and credit notes, the multi-currency stack (effective-dated rates, dual-currency postings, realised FX at settlement, period-end revaluation and presentation-currency reporting), multi-entity/intercompany (entity-scoped posting, mirrored intercompany legs, reconciliation and consolidation with eliminations), costing/valuation (moving-average item cost, landed cost allocation, real GRN/COGS GL posting), budgeting/credit/dunning (budget-vs-actual variance, customer credit limits, overdue-invoice dunning, cash-flow forecasting), deferred revenue/prepaid amortisation/recurring billing/price-list versioning, and projects/job costing (a 5th whole-posting dimension + project P&L).

**Most connected symbols**

- `BusinessToday()` — [engines/business_day.go](../../engines/business_day.go#L36) · degree 351
- `PaiseToRupees()` — [engines/finance.go](../../engines/finance.go#L27) · degree 301
- `RupeesToPaise()` — [engines/finance.go](../../engines/finance.go#L23) · degree 237
- `PostDoubleEntryTx()` — [engines/finance.go](../../engines/finance.go#L172) · degree 140
- `BusinessLocation()` — [engines/business_day.go](../../engines/business_day.go#L33) · degree 65
- `PostSalesInvoice()` — [engines/sales_invoice.go](../../engines/sales_invoice.go#L28) · degree 61

**Wired to**

- → **Persistence & Migrations** — 209 relationships, 209 inferred
- → **Procurement & Vendors** — 168 relationships, 132 inferred
- → **Document Kernel** — 164 relationships, 164 inferred
- → **Error & Message Catalog** — 110 relationships, 110 inferred
- → **Logging, Alerting & Notifications** — 100 relationships, 100 inferred
- → **Warehouse Management (WMS)** — 95 relationships, 95 inferred
- → **Event Outbox & Async Job Runner** — 58 relationships, 58 inferred
- → **Inventory & Planning** — 54 relationships, 54 inferred
- ← **Point of Sale** — 198 relationships, 193 inferred
- ← **Procurement & Vendors** — 166 relationships, 159 inferred
- ← **Inventory & Planning** — 107 relationships, 105 inferred
- ← **Fixed Assets, Service & Quality Management** — 97 relationships, 96 inferred
- ← **Orders & Fulfillment (OMS)** — 65 relationships, 63 inferred
- ← **Reporting Engine** — 61 relationships, 60 inferred
- ← **Tax & Statutory** — 57 relationships, 57 inferred
- ← **CRM & Loyalty** — 45 relationships, 35 inferred

<details><summary>98 files</summary>

- [engines/accounting_periods.go](../../engines/accounting_periods.go)
- [engines/acquirer_settlement.go](../../engines/acquirer_settlement.go)
- [engines/acquirer_upi_statements.go](../../engines/acquirer_upi_statements.go)
- [engines/acquirer_upi_unconfirmed_bills.go](../../engines/acquirer_upi_unconfirmed_bills.go)
- [engines/bank_part_match.go](../../engines/bank_part_match.go)
- [engines/bank_reconciliation.go](../../engines/bank_reconciliation.go)
- [engines/bank_reconciliation_workbench.go](../../engines/bank_reconciliation_workbench.go)
- [engines/bank_statement_import.go](../../engines/bank_statement_import.go)
- [engines/budgeting.go](../../engines/budgeting.go)
- [engines/business_day.go](../../engines/business_day.go)
- [engines/charge_codes.go](../../engines/charge_codes.go)
- [engines/charge_entries.go](../../engines/charge_entries.go)
- [engines/costing.go](../../engines/costing.go)
- [engines/credit_control.go](../../engines/credit_control.go)
- [engines/currency.go](../../engines/currency.go)
- [engines/currency_documents.go](../../engines/currency_documents.go)
- [engines/currency_fx.go](../../engines/currency_fx.go)
- [engines/currency_reports.go](../../engines/currency_reports.go)
- [engines/customer_receipt.go](../../engines/customer_receipt.go)
- [engines/customer_reference_report.go](../../engines/customer_reference_report.go)
- [engines/deferred_prepaid.go](../../engines/deferred_prepaid.go)
- [engines/expense_bill.go](../../engines/expense_bill.go)
- [engines/finance.go](../../engines/finance.go)
- [engines/finance_auditor_pack.go](../../engines/finance_auditor_pack.go)
- [engines/finance_bank_autopost.go](../../engines/finance_bank_autopost.go)
- [engines/finance_bank_line_entry.go](../../engines/finance_bank_line_entry.go)
- [engines/finance_books_retention.go](../../engines/finance_books_retention.go)
- [engines/finance_cash_position.go](../../engines/finance_cash_position.go)
- [engines/finance_close_rules.go](../../engines/finance_close_rules.go)
- [engines/finance_customer_write_off.go](../../engines/finance_customer_write_off.go)
- [engines/finance_exceptions.go](../../engines/finance_exceptions.go)
- [engines/finance_grni.go](../../engines/finance_grni.go)
- [engines/finance_month_close.go](../../engines/finance_month_close.go)
- [engines/finance_opening_balances.go](../../engines/finance_opening_balances.go)
- [engines/finance_payment_links.go](../../engines/finance_payment_links.go)
- [engines/finance_posting_rules.go](../../engines/finance_posting_rules.go)
- [engines/finance_reports.go](../../engines/finance_reports.go)
- [engines/finance_schedule3.go](../../engines/finance_schedule3.go)
- [engines/finance_year_end_close.go](../../engines/finance_year_end_close.go)
- [engines/free_text_line.go](../../engines/free_text_line.go)
- [engines/gl_account_changes.go](../../engines/gl_account_changes.go)
- [engines/gl_attribution_reports.go](../../engines/gl_attribution_reports.go)
- [engines/gl_cost_center.go](../../engines/gl_cost_center.go)
- [engines/gl_postings_guard.go](../../engines/gl_postings_guard.go)
- [engines/gl_source_line.go](../../engines/gl_source_line.go)
- [engines/intercompany.go](../../engines/intercompany.go)
- [engines/journal_dimensions.go](../../engines/journal_dimensions.go)
- [engines/journal_templates.go](../../engines/journal_templates.go)
- [engines/journal_voucher.go](../../engines/journal_voucher.go)
- [engines/location_cost_center.go](../../engines/location_cost_center.go)
- [engines/moving_cost.go](../../engines/moving_cost.go)
- [engines/moving_cost_output_pieces.go](../../engines/moving_cost_output_pieces.go)
- [engines/notes.go](../../engines/notes.go)
- [engines/order_invoice.go](../../engines/order_invoice.go)
- [engines/order_to_cash_reconciliation.go](../../engines/order_to_cash_reconciliation.go)
- [engines/partial_settlement.go](../../engines/partial_settlement.go)
- [engines/payment_bank_response.go](../../engines/payment_bank_response.go)
- [engines/payment_file.go](../../engines/payment_file.go)
- [engines/payment_proposal.go](../../engines/payment_proposal.go)
- [engines/payment_run_approval.go](../../engines/payment_run_approval.go)
- [engines/period_close.go](../../engines/period_close.go)
- [engines/posted_amounts.go](../../engines/posted_amounts.go)
- [engines/posting_actor.go](../../engines/posting_actor.go)
- [engines/posting_groups.go](../../engines/posting_groups.go)
- [engines/posting_groups_returns.go](../../engines/posting_groups_returns.go)
- [engines/posting_profiles.go](../../engines/posting_profiles.go)
- [engines/project.go](../../engines/project.go)
- [engines/project_milestone_budget.go](../../engines/project_milestone_budget.go)
- [engines/project_revenue.go](../../engines/project_revenue.go)
- [engines/project_timesheet.go](../../engines/project_timesheet.go)
- [engines/receivables_ledger_reconciliation.go](../../engines/receivables_ledger_reconciliation.go)
- [engines/reports_day_registers.go](../../engines/reports_day_registers.go)
- [engines/sales_invoice.go](../../engines/sales_invoice.go)
- [engines/setoff.go](../../engines/setoff.go)
- [engines/vendor_advance.go](../../engines/vendor_advance.go)
- [engines/vendor_advance_labels_stage148_50.go](../../engines/vendor_advance_labels_stage148_50.go)
- [engines/vendor_invoice.go](../../engines/vendor_invoice.go)
- [engines/vendor_rebate.go](../../engines/vendor_rebate.go)
- [engines/voucher.go](../../engines/voucher.go)
- [internal/server/bulk_sales.go](../../internal/server/bulk_sales.go)
- [internal/server/finance_auditor_pack.go](../../internal/server/finance_auditor_pack.go)
- [internal/server/finance_dry_run.go](../../internal/server/finance_dry_run.go)
- [internal/server/handlers_costing.go](../../internal/server/handlers_costing.go)
- [internal/server/handlers_currency_fx.go](../../internal/server/handlers_currency_fx.go)
- [internal/server/handlers_customer_receipts.go](../../internal/server/handlers_customer_receipts.go)
- [internal/server/handlers_expense_bill.go](../../internal/server/handlers_expense_bill.go)
- [internal/server/handlers_finance.go](../../internal/server/handlers_finance.go)
- [internal/server/handlers_finance_bank_files.go](../../internal/server/handlers_finance_bank_files.go)
- [internal/server/handlers_finance_close.go](../../internal/server/handlers_finance_close.go)
- [internal/server/handlers_finance_maturity.go](../../internal/server/handlers_finance_maturity.go)
- [internal/server/handlers_finance_opening.go](../../internal/server/handlers_finance_opening.go)
- [internal/server/handlers_finance_payment_links.go](../../internal/server/handlers_finance_payment_links.go)
- [internal/server/handlers_finance_write_off.go](../../internal/server/handlers_finance_write_off.go)
- [internal/server/handlers_intercompany.go](../../internal/server/handlers_intercompany.go)
- [internal/server/handlers_pim_crm.go](../../internal/server/handlers_pim_crm.go)
- [internal/server/handlers_project_billing.go](../../internal/server/handlers_project_billing.go)
- [internal/server/handlers_vendor_advance.go](../../internal/server/handlers_vendor_advance.go)
- [public/view-finance-coa.css](../../public/view-finance-coa.css)

</details>

#### Tax & Statutory

GST computation and enforcement (CGST/SGST/IGST, place-of-supply), TDS, and e-invoice (IRN) readiness - GSTIN rules, the canonical e-invoice JSON, the IRP queue and its test provider (Stage 75.2). Called from PO creation, checkout and invoicing rather than living inside any one of them. Ask 170 added the GSTR-1 and GSTR-2B files and export under LUT.

**Most connected symbols**

- `round2()` — [engines/gst.go](../../engines/gst.go#L17) · degree 322
- `truthy()` — [engines/gst_place_of_supply.go](../../engines/gst_place_of_supply.go#L309) · degree 37
- `BuildCanonicalTaxDocument()` — [engines/einvoice.go](../../engines/einvoice.go#L620) · degree 26
- `PayVendorInvoiceWithTDS()` — [engines/tds.go](../../engines/tds.go#L48) · degree 26
- `StateCodeFromGSTIN()` — [engines/gst_place_of_supply.go](../../engines/gst_place_of_supply.go#L68) · degree 23
- `IRPRecord` — [engines/einvoice_worker.go](../../engines/einvoice_worker.go#L31) · degree 21

**Wired to**

- → **Finance & General Ledger** — 57 relationships, 57 inferred
- → **Procurement & Vendors** — 54 relationships, 52 inferred
- → **Persistence & Migrations** — 53 relationships, 53 inferred
- → **Document Kernel** — 52 relationships, 50 inferred
- → **Error & Message Catalog** — 41 relationships, 41 inferred
- → **Logging, Alerting & Notifications** — 25 relationships, 25 inferred
- → **Device Printing (PrintBridge)** — 25 relationships, 20 inferred
- → **Event Outbox & Async Job Runner** — 20 relationships, 20 inferred
- ← **Procurement & Vendors** — 129 relationships, 127 inferred
- ← **Point of Sale** — 63 relationships, 62 inferred
- ← **Inventory & Planning** — 50 relationships, 50 inferred
- ← **Orders & Fulfillment (OMS)** — 44 relationships, 41 inferred
- ← **Device Printing (PrintBridge)** — 32 relationships, 32 inferred
- ← **Finance & General Ledger** — 30 relationships, 28 inferred
- ← **CRM & Loyalty** — 27 relationships, 27 inferred
- ← **Document Kernel** — 27 relationships, 27 inferred

<details><summary>25 files</summary>

- [engines/amount_words.go](../../engines/amount_words.go)
- [engines/einvoice.go](../../engines/einvoice.go)
- [engines/einvoice_controls.go](../../engines/einvoice_controls.go)
- [engines/einvoice_provider.go](../../engines/einvoice_provider.go)
- [engines/einvoice_worker.go](../../engines/einvoice_worker.go)
- [engines/ewaybill.go](../../engines/ewaybill.go)
- [engines/gst.go](../../engines/gst.go)
- [engines/gst_export_lut.go](../../engines/gst_export_lut.go)
- [engines/gst_place_of_supply.go](../../engines/gst_place_of_supply.go)
- [engines/gstr1_amendments.go](../../engines/gstr1_amendments.go)
- [engines/gstr1_json.go](../../engines/gstr1_json.go)
- [engines/gstr1_lock.go](../../engines/gstr1_lock.go)
- [engines/gstr1_till_sales.go](../../engines/gstr1_till_sales.go)
- [engines/gstr2b_reconcile.go](../../engines/gstr2b_reconcile.go)
- [engines/itc_bands_stage148_42.go](../../engines/itc_bands_stage148_42.go)
- [engines/regions.go](../../engines/regions.go)
- [engines/supply_state.go](../../engines/supply_state.go)
- [engines/tax_ids.go](../../engines/tax_ids.go)
- [engines/tds.go](../../engines/tds.go)
- [engines/tds_vendor_returns.go](../../engines/tds_vendor_returns.go)
- [internal/server/handlers_einvoice.go](../../internal/server/handlers_einvoice.go)
- [internal/server/handlers_ewaybill.go](../../internal/server/handlers_ewaybill.go)
- [internal/server/handlers_finance_tds.go](../../internal/server/handlers_finance_tds.go)
- [internal/server/handlers_gst_returns_files.go](../../internal/server/handlers_gst_returns_files.go)
- [internal/server/handlers_gstr1_setoff.go](../../internal/server/handlers_gstr1_setoff.go)

</details>

#### Procurement & Vendors

Purchase Requisition → RFQ and vendor-quote comparison → Purchase Order → GRN → three-way-matched Vendor Invoice → payment, with the requisition catalog and sourcing rules. Also Purchase Return (Stage 57.15): return to vendor against the original GRN, stock out and an automatic Debit Note. Goods receipt in steps (Stage 94): receive, verify, price check into child GRNs, MRP per batch and posting per child, the invoice-vs-GRN note, the auto vendor bill, optional payment, correct after posting, and the grn_line / grn_line_change reports. Bulk Purchase Upload (Stage 129): vendors, designs, POs and the goods receipts of their bills from one Excel file. Ask 168 adds rate and blanket contracts with release POs, service POs with service entry sheets, supplier onboarding with an approved vendor list, and the supplier portal (orders, ASNs, bills, payments).

**Most connected symbols**

- `firstNonEmpty()` — [engines/purchase_order.go](../../engines/purchase_order.go#L441) · degree 538
- `fetchDocData()` — [engines/purchase_order.go](../../engines/purchase_order.go#L327) · degree 291
- `GetGRNStepView()` — [engines/grn_steps.go](../../engines/grn_steps.go#L1637) · degree 62
- `requireDocPermission()` — [internal/server/handlers_po_design.go](../../internal/server/handlers_po_design.go#L20) · degree 58
- `bpRun` — [internal/server/bulk_purchase.go](../../internal/server/bulk_purchase.go#L547) · degree 50
- `PostPurchaseReturn()` — [engines/purchase_return.go](../../engines/purchase_return.go#L444) · degree 48

**Wired to**

- → **Document Kernel** — 316 relationships, 313 inferred
- → **Finance & General Ledger** — 166 relationships, 159 inferred
- → **Persistence & Migrations** — 150 relationships, 150 inferred
- → **Warehouse Management (WMS)** — 133 relationships, 133 inferred
- → **Tax & Statutory** — 129 relationships, 127 inferred
- → **Error & Message Catalog** — 122 relationships, 122 inferred
- → **Bulk Data I/O** — 85 relationships, 76 inferred
- → **Inventory & Planning** — 79 relationships, 77 inferred
- ← **Inventory & Planning** — 173 relationships, 161 inferred
- ← **Finance & General Ledger** — 168 relationships, 132 inferred
- ← **Fixed Assets, Service & Quality Management** — 107 relationships, 107 inferred
- ← **Product Information (PIM)** — 82 relationships, 80 inferred
- ← **Device Printing (PrintBridge)** — 79 relationships, 76 inferred
- ← **Document Kernel** — 68 relationships, 68 inferred
- ← **Reporting Engine** — 62 relationships, 58 inferred
- ← **Orders & Fulfillment (OMS)** — 60 relationships, 58 inferred

<details><summary>81 files</summary>

- [engines/backorder_list.go](../../engines/backorder_list.go)
- [engines/company_item.go](../../engines/company_item.go)
- [engines/data_healer_buying_type.go](../../engines/data_healer_buying_type.go)
- [engines/day_limits.go](../../engines/day_limits.go)
- [engines/department_budget.go](../../engines/department_budget.go)
- [engines/department_budget_check.go](../../engines/department_budget_check.go)
- [engines/dropship_stage148_32.go](../../engines/dropship_stage148_32.go)
- [engines/expected_arrivals_stage148_34.go](../../engines/expected_arrivals_stage148_34.go)
- [engines/gate_entry.go](../../engines/gate_entry.go)
- [engines/goods_before_po_stage148_38.go](../../engines/goods_before_po_stage148_38.go)
- [engines/grn_inbox_stage148_49.go](../../engines/grn_inbox_stage148_49.go)
- [engines/grn_pricing.go](../../engines/grn_pricing.go)
- [engines/grn_steps.go](../../engines/grn_steps.go)
- [engines/grn_steps_post.go](../../engines/grn_steps_post.go)
- [engines/grn_steps_reports.go](../../engines/grn_steps_reports.go)
- [engines/item_names.go](../../engines/item_names.go)
- [engines/mrp_rules.go](../../engines/mrp_rules.go)
- [engines/oms_best_score.go](../../engines/oms_best_score.go)
- [engines/pack_units_stage148_35.go](../../engines/pack_units_stage148_35.go)
- [engines/po_approval_rules_stage148_39.go](../../engines/po_approval_rules_stage148_39.go)
- [engines/po_auto_cancel.go](../../engines/po_auto_cancel.go)
- [engines/po_design.go](../../engines/po_design.go)
- [engines/po_design_agreement.go](../../engines/po_design_agreement.go)
- [engines/po_line_control.go](../../engines/po_line_control.go)
- [engines/po_receipt_policy.go](../../engines/po_receipt_policy.go)
- [engines/po_rule_roles_stage148_47.go](../../engines/po_rule_roles_stage148_47.go)
- [engines/po_terms.go](../../engines/po_terms.go)
- [engines/procurement.go](../../engines/procurement.go)
- [engines/procurement_approval_impact.go](../../engines/procurement_approval_impact.go)
- [engines/procurement_buying_type.go](../../engines/procurement_buying_type.go)
- [engines/procurement_company_charge.go](../../engines/procurement_company_charge.go)
- [engines/procurement_company_reports.go](../../engines/procurement_company_reports.go)
- [engines/procurement_company_use.go](../../engines/procurement_company_use.go)
- [engines/procurement_department.go](../../engines/procurement_department.go)
- [engines/procurement_last_rate.go](../../engines/procurement_last_rate.go)
- [engines/procurement_po_mail.go](../../engines/procurement_po_mail.go)
- [engines/procurement_purchase_to_store.go](../../engines/procurement_purchase_to_store.go)
- [engines/procurement_sold_before_due.go](../../engines/procurement_sold_before_due.go)
- [engines/purchase_contract.go](../../engines/purchase_contract.go)
- [engines/purchase_order.go](../../engines/purchase_order.go)
- [engines/purchase_rate.go](../../engines/purchase_rate.go)
- [engines/purchase_requisition_catalog.go](../../engines/purchase_requisition_catalog.go)
- [engines/purchase_return.go](../../engines/purchase_return.go)
- [engines/purchasing_conveniences.go](../../engines/purchasing_conveniences.go)
- [engines/requisition_lines.go](../../engines/requisition_lines.go)
- [engines/rfq.go](../../engines/rfq.go)
- [engines/rfq_sourcing.go](../../engines/rfq_sourcing.go)
- [engines/service_entry.go](../../engines/service_entry.go)
- [engines/ship_limits.go](../../engines/ship_limits.go)
- [engines/sourcing.go](../../engines/sourcing.go)
- [engines/supplier_portal_orders.go](../../engines/supplier_portal_orders.go)
- [engines/vendor_bill_group.go](../../engines/vendor_bill_group.go)
- [engines/vendor_change.go](../../engines/vendor_change.go)
- [engines/vendor_master.go](../../engines/vendor_master.go)
- [engines/vendor_onboarding.go](../../engines/vendor_onboarding.go)
- [engines/vendor_po_link.go](../../engines/vendor_po_link.go)
- [engines/vendor_price_agreement.go](../../engines/vendor_price_agreement.go)
- [engines/vendor_scorecard.go](../../engines/vendor_scorecard.go)
- [internal/server/bulk_purchase.go](../../internal/server/bulk_purchase.go)
- [internal/server/bulk_purchase_bills.go](../../internal/server/bulk_purchase_bills.go)
- [internal/server/bulk_purchase_send.go](../../internal/server/bulk_purchase_send.go)
- [internal/server/bulk_purchase_template.go](../../internal/server/bulk_purchase_template.go)
- [internal/server/bulk_purchase_template.xlsx](../../internal/server/bulk_purchase_template.xlsx)
- [internal/server/handlers_approval_impact.go](../../internal/server/handlers_approval_impact.go)
- [internal/server/handlers_grn_steps.go](../../internal/server/handlers_grn_steps.go)
- [internal/server/handlers_po_design.go](../../internal/server/handlers_po_design.go)
- [internal/server/handlers_po_line_control.go](../../internal/server/handlers_po_line_control.go)
- [internal/server/handlers_po_policy.go](../../internal/server/handlers_po_policy.go)
- [internal/server/handlers_procurement_contracts.go](../../internal/server/handlers_procurement_contracts.go)
- [internal/server/handlers_procurement_purchase_to_store.go](../../internal/server/handlers_procurement_purchase_to_store.go)
- [internal/server/handlers_purchase_order.go](../../internal/server/handlers_purchase_order.go)
- [internal/server/handlers_purchase_return.go](../../internal/server/handlers_purchase_return.go)
- [internal/server/handlers_purchase_trust.go](../../internal/server/handlers_purchase_trust.go)
- [internal/server/handlers_rfq.go](../../internal/server/handlers_rfq.go)
- [internal/server/handlers_supplier_portal.go](../../internal/server/handlers_supplier_portal.go)
- [internal/server/handlers_vendor_bill_group.go](../../internal/server/handlers_vendor_bill_group.go)
- [internal/server/handlers_vendor_onboarding.go](../../internal/server/handlers_vendor_onboarding.go)
- [internal/server/handlers_vendor_po_link.go](../../internal/server/handlers_vendor_po_link.go)
- [public/grn-steps.js](../../public/grn-steps.js)
- [public/view-purchase-jobs.css](../../public/view-purchase-jobs.css)
- [public/view-purchase-jobs.js](../../public/view-purchase-jobs.js)

</details>

#### Inventory & Planning

Stock ledger and Available-to-Sell read model (Available − Reserved − Safety Stock − Channel Holds), item lookup by SKU/barcode, location masters, transfer orders, the replenishment/velocity/demand-forecast engines, and planning depth (trend-weighted forecasting, per-item reorder-point config, demand/supply pegging, and a report wired onto the existing production capacity scheduler). The item master asked once (Stage 89): org item defaults, kinds of item, where each field is asked (Item / PO / GRN), attributes mapped to the type, and the admin's treatment correction after stock moves. Stage 88.5: the Inventory module's dashboard, its ledger page, the stock adjustment (InventoryAdjustment, stock + GL) and the MRP Change. Stage 145: Stock on Hand by design (Design No, the short Item Name, attribute columns) at the top-bar store. Ask 324: stock requests between locations (ask, accept, pack, dispatch, receive; daily auto requests) and the engine that ranks which locations should send. Asks 323/331: the network planning run (forecast, safety stock, allocation across locations, proposals reviewed and approved into POs and stock requests, readiness checks, daily stock history, transfer lanes and vendor lead times). Ask 363: the item search by every word or by one field or attribute (q_by), and an item's Design No · Combination ID for any screen (items/describe).

**Most connected symbols**

- `ResolveItemBySKU()` — [engines/item_lookup.go](../../engines/item_lookup.go#L54) · degree 90
- `PostInventoryLedger()` — [engines/inventory.go](../../engines/inventory.go#L169) · degree 78
- `ReceiveTransferOrderLines()` — [engines/transfer_lifecycle.go](../../engines/transfer_lifecycle.go#L384) · degree 52
- `insertStockLedgerEntry()` — [engines/inventory.go](../../engines/inventory.go#L61) · degree 38
- `IssueMaterial()` — [engines/material_issue.go](../../engines/material_issue.go#L207) · degree 34
- `.execute()` — [engines/planning_run.go](../../engines/planning_run.go#L251) · degree 33

**Wired to**

- → **Procurement & Vendors** — 173 relationships, 161 inferred
- → **Persistence & Migrations** — 169 relationships, 169 inferred
- → **Error & Message Catalog** — 148 relationships, 148 inferred
- → **Document Kernel** — 148 relationships, 144 inferred
- → **Finance & General Ledger** — 107 relationships, 105 inferred
- → **Warehouse Management (WMS)** — 88 relationships, 84 inferred
- → **Tenancy, Packaging & Settings** — 78 relationships, 74 inferred
- → **Logging, Alerting & Notifications** — 67 relationships, 67 inferred
- ← **Procurement & Vendors** — 79 relationships, 77 inferred
- ← **Warehouse Management (WMS)** — 61 relationships, 55 inferred
- ← **Orders & Fulfillment (OMS)** — 60 relationships, 55 inferred
- ← **Finance & General Ledger** — 54 relationships, 54 inferred
- ← **Point of Sale** — 48 relationships, 40 inferred
- ← **Fixed Assets, Service & Quality Management** — 41 relationships, 39 inferred
- ← **Document Kernel** — 32 relationships, 29 inferred
- ← **Manufacturing & MRP** — 29 relationships, 26 inferred

<details><summary>92 files</summary>

- [engines/availability_network.go](../../engines/availability_network.go)
- [engines/backflush_rules.go](../../engines/backflush_rules.go)
- [engines/cities.go](../../engines/cities.go)
- [engines/cities.json](../../engines/cities.json)
- [engines/consumption_entry.go](../../engines/consumption_entry.go)
- [engines/delivery_challan.go](../../engines/delivery_challan.go)
- [engines/grn_item_values.go](../../engines/grn_item_values.go)
- [engines/inventory.go](../../engines/inventory.go)
- [engines/inventory_adjustment_ext.go](../../engines/inventory_adjustment_ext.go)
- [engines/inventory_daily_position.go](../../engines/inventory_daily_position.go)
- [engines/inventory_documents.go](../../engines/inventory_documents.go)
- [engines/inventory_entity_guard.go](../../engines/inventory_entity_guard.go)
- [engines/inventory_intercompany_stock.go](../../engines/inventory_intercompany_stock.go)
- [engines/inventory_ledger_journey.go](../../engines/inventory_ledger_journey.go)
- [engines/inventory_ledger_snapshot.go](../../engines/inventory_ledger_snapshot.go)
- [engines/inventory_ledger_stock_location.go](../../engines/inventory_ledger_stock_location.go)
- [engines/inventory_mrp_change_lines.go](../../engines/inventory_mrp_change_lines.go)
- [engines/inventory_rebalance.go](../../engines/inventory_rebalance.go)
- [engines/inventory_request_sourcing.go](../../engines/inventory_request_sourcing.go)
- [engines/inventory_stock_health.go](../../engines/inventory_stock_health.go)
- [engines/inventory_stock_location_split.go](../../engines/inventory_stock_location_split.go)
- [engines/inventory_stock_requests.go](../../engines/inventory_stock_requests.go)
- [engines/inventory_stock_view.go](../../engines/inventory_stock_view.go)
- [engines/inventory_transfer_lanes.go](../../engines/inventory_transfer_lanes.go)
- [engines/inventory_transit_posting.go](../../engines/inventory_transit_posting.go)
- [engines/item_alias.go](../../engines/item_alias.go)
- [engines/item_attribute_map.go](../../engines/item_attribute_map.go)
- [engines/item_exceptions.go](../../engines/item_exceptions.go)
- [engines/item_lookup.go](../../engines/item_lookup.go)
- [engines/item_master_reports.go](../../engines/item_master_reports.go)
- [engines/item_policy.go](../../engines/item_policy.go)
- [engines/item_release.go](../../engines/item_release.go)
- [engines/item_setup.go](../../engines/item_setup.go)
- [engines/item_tax_change.go](../../engines/item_tax_change.go)
- [engines/item_treatment_correction.go](../../engines/item_treatment_correction.go)
- [engines/item_types.go](../../engines/item_types.go)
- [engines/line_upload.go](../../engines/line_upload.go)
- [engines/location_identity.go](../../engines/location_identity.go)
- [engines/location_masters.go](../../engines/location_masters.go)
- [engines/material_issue.go](../../engines/material_issue.go)
- [engines/memo_stock.go](../../engines/memo_stock.go)
- [engines/negative_stock_policy.go](../../engines/negative_stock_policy.go)
- [engines/optimization.go](../../engines/optimization.go)
- [engines/piece_hold_stage148_41.go](../../engines/piece_hold_stage148_41.go)
- [engines/planning.go](../../engines/planning.go)
- [engines/planning_allocate.go](../../engines/planning_allocate.go)
- [engines/planning_allocate_gap.go](../../engines/planning_allocate_gap.go)
- [engines/planning_demand.go](../../engines/planning_demand.go)
- [engines/planning_forecast.go](../../engines/planning_forecast.go)
- [engines/planning_forecast_adjust.go](../../engines/planning_forecast_adjust.go)
- [engines/planning_forecast_methods.go](../../engines/planning_forecast_methods.go)
- [engines/planning_kpis.go](../../engines/planning_kpis.go)
- [engines/planning_outcome.go](../../engines/planning_outcome.go)
- [engines/planning_policy.go](../../engines/planning_policy.go)
- [engines/planning_policy_simulator.go](../../engines/planning_policy_simulator.go)
- [engines/planning_readiness.go](../../engines/planning_readiness.go)
- [engines/planning_review.go](../../engines/planning_review.go)
- [engines/planning_run.go](../../engines/planning_run.go)
- [engines/planning_safety.go](../../engines/planning_safety.go)
- [engines/planning_season_buy.go](../../engines/planning_season_buy.go)
- [engines/planning_settings.go](../../engines/planning_settings.go)
- [engines/procurement_open_to_buy.go](../../engines/procurement_open_to_buy.go)
- [engines/procurement_vendor_lead_time.go](../../engines/procurement_vendor_lead_time.go)
- [engines/reorder_position.go](../../engines/reorder_position.go)
- [engines/reservation_sweeper.go](../../engines/reservation_sweeper.go)
- [engines/reserved_stock.go](../../engines/reserved_stock.go)
- [engines/stock_book_ledger.go](../../engines/stock_book_ledger.go)
- [engines/stock_ledger_idempotency.go](../../engines/stock_ledger_idempotency.go)
- [engines/stock_location_txn_defaults.go](../../engines/stock_location_txn_defaults.go)
- [engines/stock_locations.go](../../engines/stock_locations.go)
- [engines/stock_locations_doc_lines.go](../../engines/stock_locations_doc_lines.go)
- [engines/store_item_rules.go](../../engines/store_item_rules.go)
- [engines/supply_proposals.go](../../engines/supply_proposals.go)
- [engines/transfer_allocation.go](../../engines/transfer_allocation.go)
- [engines/transfer_fill_policy.go](../../engines/transfer_fill_policy.go)
- [engines/transfer_lifecycle.go](../../engines/transfer_lifecycle.go)
- [engines/transfer_orders.go](../../engines/transfer_orders.go)
- [engines/transfer_reserve.go](../../engines/transfer_reserve.go)
- [engines/transfer_store_scope.go](../../engines/transfer_store_scope.go)
- [engines/transfer_waves.go](../../engines/transfer_waves.go)
- [internal/server/handlers_cities.go](../../internal/server/handlers_cities.go)
- [internal/server/handlers_inventory_erp.go](../../internal/server/handlers_inventory_erp.go)
- [internal/server/handlers_inventory_planning.go](../../internal/server/handlers_inventory_planning.go)
- [internal/server/handlers_item_master.go](../../internal/server/handlers_item_master.go)
- [internal/server/handlers_item_search.go](../../internal/server/handlers_item_search.go)
- [internal/server/handlers_item_setup.go](../../internal/server/handlers_item_setup.go)
- [internal/server/handlers_piece_hold.go](../../internal/server/handlers_piece_hold.go)
- [internal/server/handlers_stock_locations.go](../../internal/server/handlers_stock_locations.go)
- [internal/server/handlers_stock_requests.go](../../internal/server/handlers_stock_requests.go)
- [internal/server/handlers_supply_proposals.go](../../internal/server/handlers_supply_proposals.go)
- [internal/server/handlers_transfers.go](../../internal/server/handlers_transfers.go)
- [internal/server/transfer_allocation_sheet.go](../../internal/server/transfer_allocation_sheet.go)

</details>

#### Warehouse Management (WMS)

Receiving, put-away, slotting, picking, pack counts, 3PL billing, productivity tracking and robotics hooks — the enterprise warehouse tier on top of plain inventory. Stage 42.1 adds the traceability foundation: per-item batch/serial tracking flags and shelf-life rules, the Batch master, a bin_stock_batch sub-ledger that breaks bin stock down by lot the same way bin_stock breaks down inventory_availability, batch capture at receipt, FEFO allocation behind one AllocateFromStock choke point both pick-list generators call, the expiry and hold gates that filter it, and recall traceability as reports read off the batch-stamped stock ledger. 42.1.8 adds the serial half (42.D3: batch and serial, not batch-only) — the SerialNumber register, one document per physical unit rather than a further bin_stock breakdown, capture at receipt/putaway/allocate/ship/return/scrap through one TransitionSerialStatus choke point, a reserved_for check that makes 'verify at pack' a real order-identity check, and the same stock-ledger-as-history pattern for serial-inquiry/serial-movement-history. 42.1.7 adds outbound lottable validation (the LottableConstraint master + ValidateLotForCustomer). 42.1.10 adds UOM conversion (the UOM/UOMConversion masters + the ConvertUOMQty choke point, wired into cartonization/pick-UoM-display/3PL billing units). 42.1.11 adds a hand-rolled Code 128 encoder + SVG renderer, closing the browser-print fallback's plain-text 'barcode' gap (the PrintBridge silent-print path already had a real one via ZPL's native ^BC command). Phase 42.2 (the task spine) adds the WarehouseTask doctype - one object every floor action emits into - with TransitionWarehouseTaskStatus as its lifecycle choke point, and retrofits PutawayToBin/ExecuteBinReplenishment/CrossDockPutaway/PostCycleCountAdjustment/ScanPickItem to additively log a Completed task via LogCompletedWarehouseTask.

**Most connected symbols**

- `numFromInterface()` — [engines/wms.go](../../engines/wms.go#L895) · degree 635
- `requireRecordInScope()` — [internal/server/wms_store_scope.go](../../internal/server/wms_store_scope.go#L24) · degree 82
- `postGRNReceiptPartTx()` — [engines/wms_receiving.go](../../engines/wms_receiving.go#L121) · degree 31
- `requireStoreInScope()` — [internal/server/wms_store_scope.go](../../internal/server/wms_store_scope.go#L65) · degree 30
- `PostGRNReceiptWithQC()` — [engines/wms_receiving.go](../../engines/wms_receiving.go#L43) · degree 29
- `PostCycleCountAdjustment()` — [engines/wms.go](../../engines/wms.go#L750) · degree 26

**Wired to**

- → **Persistence & Migrations** — 210 relationships, 210 inferred
- → **Error & Message Catalog** — 145 relationships, 145 inferred
- → **Logging, Alerting & Notifications** — 90 relationships, 90 inferred
- → **Document Kernel** — 62 relationships, 62 inferred
- → **Inventory & Planning** — 61 relationships, 55 inferred
- → **Extension Platform** — 36 relationships, 36 inferred
- → **Reporting Engine** — 36 relationships, 36 inferred
- → **Procurement & Vendors** — 35 relationships, 34 inferred
- ← **Procurement & Vendors** — 133 relationships, 133 inferred
- ← **Finance & General Ledger** — 95 relationships, 95 inferred
- ← **Inventory & Planning** — 88 relationships, 84 inferred
- ← **Orders & Fulfillment (OMS)** — 71 relationships, 70 inferred
- ← **Fixed Assets, Service & Quality Management** — 56 relationships, 56 inferred
- ← **Document Kernel** — 29 relationships, 29 inferred
- ← **HR & Payroll** — 26 relationships, 26 inferred
- ← **CRM & Loyalty** — 25 relationships, 25 inferred

<details><summary>70 files</summary>

- [engines/bin_generator.go](../../engines/bin_generator.go)
- [engines/code128.go](../../engines/code128.go)
- [engines/flow_block.go](../../engines/flow_block.go)
- [engines/piece_attribute_correction.go](../../engines/piece_attribute_correction.go)
- [engines/piece_codes.go](../../engines/piece_codes.go)
- [engines/putaway_rules.go](../../engines/putaway_rules.go)
- [engines/putaway_split.go](../../engines/putaway_split.go)
- [engines/serial_reports.go](../../engines/serial_reports.go)
- [engines/serial_tracking.go](../../engines/serial_tracking.go)
- [engines/short_pick_hold.go](../../engines/short_pick_hold.go)
- [engines/traceability.go](../../engines/traceability.go)
- [engines/traceability_reports.go](../../engines/traceability_reports.go)
- [engines/uom.go](../../engines/uom.go)
- [engines/warehouse_cockpit.go](../../engines/warehouse_cockpit.go)
- [engines/warehouse_task.go](../../engines/warehouse_task.go)
- [engines/warehouse_work_queue.go](../../engines/warehouse_work_queue.go)
- [engines/wms.go](../../engines/wms.go)
- [engines/wms_3pl_billing.go](../../engines/wms_3pl_billing.go)
- [engines/wms_bin_allocation.go](../../engines/wms_bin_allocation.go)
- [engines/wms_bin_move.go](../../engines/wms_bin_move.go)
- [engines/wms_bin_rules.go](../../engines/wms_bin_rules.go)
- [engines/wms_cartonization_v2.go](../../engines/wms_cartonization_v2.go)
- [engines/wms_count_sheet.go](../../engines/wms_count_sheet.go)
- [engines/wms_deconsolidation.go](../../engines/wms_deconsolidation.go)
- [engines/wms_facility.go](../../engines/wms_facility.go)
- [engines/wms_gaps.go](../../engines/wms_gaps.go)
- [engines/wms_holds.go](../../engines/wms_holds.go)
- [engines/wms_inbound_work.go](../../engines/wms_inbound_work.go)
- [engines/wms_labour_billing.go](../../engines/wms_labour_billing.go)
- [engines/wms_labour_explain.go](../../engines/wms_labour_explain.go)
- [engines/wms_loading.go](../../engines/wms_loading.go)
- [engines/wms_outbound_work.go](../../engines/wms_outbound_work.go)
- [engines/wms_owner_isolation.go](../../engines/wms_owner_isolation.go)
- [engines/wms_owner_stock.go](../../engines/wms_owner_stock.go)
- [engines/wms_pack_count.go](../../engines/wms_pack_count.go)
- [engines/wms_pack_station.go](../../engines/wms_pack_station.go)
- [engines/wms_physical_inventory.go](../../engines/wms_physical_inventory.go)
- [engines/wms_picking.go](../../engines/wms_picking.go)
- [engines/wms_preship.go](../../engines/wms_preship.go)
- [engines/wms_productivity.go](../../engines/wms_productivity.go)
- [engines/wms_putaway_all.go](../../engines/wms_putaway_all.go)
- [engines/wms_putaway_directed.go](../../engines/wms_putaway_directed.go)
- [engines/wms_putaway_ext.go](../../engines/wms_putaway_ext.go)
- [engines/wms_receiving.go](../../engines/wms_receiving.go)
- [engines/wms_robotics.go](../../engines/wms_robotics.go)
- [engines/wms_setup.go](../../engines/wms_setup.go)
- [engines/wms_single_owner.go](../../engines/wms_single_owner.go)
- [engines/wms_slotting.go](../../engines/wms_slotting.go)
- [engines/wms_sortation.go](../../engines/wms_sortation.go)
- [engines/wms_storage_snapshot.go](../../engines/wms_storage_snapshot.go)
- [engines/wms_store_scope.go](../../engines/wms_store_scope.go)
- [engines/wms_vas.go](../../engines/wms_vas.go)
- [engines/wms_wave.go](../../engines/wms_wave.go)
- [engines/work_queue_emitters.go](../../engines/work_queue_emitters.go)
- [internal/server/handlers_bin_generator.go](../../internal/server/handlers_bin_generator.go)
- [internal/server/handlers_inbound_work.go](../../internal/server/handlers_inbound_work.go)
- [internal/server/handlers_outbound_work.go](../../internal/server/handlers_outbound_work.go)
- [internal/server/handlers_owner_isolation.go](../../internal/server/handlers_owner_isolation.go)
- [internal/server/handlers_piece_attributes.go](../../internal/server/handlers_piece_attributes.go)
- [internal/server/handlers_traceability.go](../../internal/server/handlers_traceability.go)
- [internal/server/handlers_warehouse_task.go](../../internal/server/handlers_warehouse_task.go)
- [internal/server/handlers_wms.go](../../internal/server/handlers_wms.go)
- [internal/server/handlers_wms_all.go](../../internal/server/handlers_wms_all.go)
- [internal/server/handlers_wms_enterprise.go](../../internal/server/handlers_wms_enterprise.go)
- [internal/server/handlers_wms_inventory_depth.go](../../internal/server/handlers_wms_inventory_depth.go)
- [internal/server/handlers_wms_labour_billing.go](../../internal/server/handlers_wms_labour_billing.go)
- [internal/server/handlers_wms_outbound.go](../../internal/server/handlers_wms_outbound.go)
- [internal/server/handlers_wms_p2.go](../../internal/server/handlers_wms_p2.go)
- [internal/server/handlers_work_queue.go](../../internal/server/handlers_work_queue.go)
- [internal/server/wms_store_scope.go](../../internal/server/wms_store_scope.go)

</details>

#### Orders & Fulfillment (OMS)

The order lifecycle: capture, allocation and sourcing, reservation, store/warehouse pick-pack, shipment, and Return Anywhere with RTO/QC/refund. Stage 35 adds the OMS Console (the faceted cross-channel queue, one-call order detail, report-backed tiles, bulk actions and global search), the order-mutation surface (item-level hold, edit, switch facility, priority, split), the outbound document chain, courier/channel integrations, and bundle/kit fulfillment with virtual-SKU availability and atomic stocked-kit assembly. Stage 88: one page per step (Pending Orders, Pick, Pack, Ship, Settlements, OMS settings), the Pending gate with the answer pushed to the channel, and the two bills - the OMS bill at Pack, the posted ERP bill at manifest handover.

**Most connected symbols**

- `CreateSalesOrder()` — [engines/orders.go](../../engines/orders.go#L243) · degree 61
- `ProcessRefundRequest()` — [engines/returns.go](../../engines/returns.go#L1302) · degree 55
- `ApplyReturnQC()` — [engines/returns.go](../../engines/returns.go#L801) · degree 52
- `TransitionTaskStatus()` — [engines/fulfillment.go](../../engines/fulfillment.go#L315) · degree 41
- `fetchSalesOrder()` — [engines/orders.go](../../engines/orders.go#L649) · degree 34
- `hopTask()` — [engines/oms_hop.go](../../engines/oms_hop.go#L155) · degree 33

**Wired to**

- → **Document Kernel** — 123 relationships, 123 inferred
- → **Persistence & Migrations** — 114 relationships, 114 inferred
- → **Error & Message Catalog** — 102 relationships, 102 inferred
- → **Warehouse Management (WMS)** — 71 relationships, 70 inferred
- → **Finance & General Ledger** — 65 relationships, 63 inferred
- → **Logging, Alerting & Notifications** — 63 relationships, 63 inferred
- → **Inventory & Planning** — 60 relationships, 55 inferred
- → **Procurement & Vendors** — 60 relationships, 58 inferred
- ← **Channel Connectors** — 42 relationships, 38 inferred
- ← **Inventory & Planning** — 33 relationships, 31 inferred
- ← **Procurement & Vendors** — 33 relationships, 25 inferred
- ← **Finance & General Ledger** — 32 relationships, 30 inferred
- ← **Point of Sale** — 30 relationships, 23 inferred
- ← **Shipping & Logistics** — 23 relationships, 23 inferred
- ← **Warehouse Management (WMS)** — 18 relationships, 17 inferred
- ← **Product Information (PIM)** — 12 relationships, 11 inferred

<details><summary>63 files</summary>

- [engines/b2b_pricing.go](../../engines/b2b_pricing.go)
- [engines/brand_restrictions_stage148_43.go](../../engines/brand_restrictions_stage148_43.go)
- [engines/bundles.go](../../engines/bundles.go)
- [engines/cancellation_credit_note.go](../../engines/cancellation_credit_note.go)
- [engines/custom_orders_stage148_36.go](../../engines/custom_orders_stage148_36.go)
- [engines/fulfillment.go](../../engines/fulfillment.go)
- [engines/fulfillment_pickpack.go](../../engines/fulfillment_pickpack.go)
- [engines/gate_pass.go](../../engines/gate_pass.go)
- [engines/gift_return_stage148_45.go](../../engines/gift_return_stage148_45.go)
- [engines/oms_backorder.go](../../engines/oms_backorder.go)
- [engines/oms_bill.go](../../engines/oms_bill.go)
- [engines/oms_bill_shipping_stage148_46.go](../../engines/oms_bill_shipping_stage148_46.go)
- [engines/oms_channels_dashboard.go](../../engines/oms_channels_dashboard.go)
- [engines/oms_console.go](../../engines/oms_console.go)
- [engines/oms_convert_to_bill.go](../../engines/oms_convert_to_bill.go)
- [engines/oms_discount_types.go](../../engines/oms_discount_types.go)
- [engines/oms_exception_queues.go](../../engines/oms_exception_queues.go)
- [engines/oms_freight.go](../../engines/oms_freight.go)
- [engines/oms_hop.go](../../engines/oms_hop.go)
- [engines/oms_hop_report.go](../../engines/oms_hop_report.go)
- [engines/oms_payment_events.go](../../engines/oms_payment_events.go)
- [engines/oms_pending_gate.go](../../engines/oms_pending_gate.go)
- [engines/oms_process.go](../../engines/oms_process.go)
- [engines/oms_reports.go](../../engines/oms_reports.go)
- [engines/oms_risk_hold.go](../../engines/oms_risk_hold.go)
- [engines/oms_store_hours.go](../../engines/oms_store_hours.go)
- [engines/oms_store_pickup.go](../../engines/oms_store_pickup.go)
- [engines/oms_store_scorecard.go](../../engines/oms_store_scorecard.go)
- [engines/oms_substitution.go](../../engines/oms_substitution.go)
- [engines/order_changes.go](../../engines/order_changes.go)
- [engines/order_charges.go](../../engines/order_charges.go)
- [engines/order_mutations.go](../../engines/order_mutations.go)
- [engines/orders.go](../../engines/orders.go)
- [engines/pack_invoice.go](../../engines/pack_invoice.go)
- [engines/price_list_gst.go](../../engines/price_list_gst.go)
- [engines/promise_date.go](../../engines/promise_date.go)
- [engines/return_dispositions.go](../../engines/return_dispositions.go)
- [engines/return_routing.go](../../engines/return_routing.go)
- [engines/returns.go](../../engines/returns.go)
- [engines/returns_centralised.go](../../engines/returns_centralised.go)
- [engines/returns_ledger_backfill.go](../../engines/returns_ledger_backfill.go)
- [engines/returns_store_scope.go](../../engines/returns_store_scope.go)
- [engines/settlement_reconciliation.go](../../engines/settlement_reconciliation.go)
- [engines/shipping_package.go](../../engines/shipping_package.go)
- [engines/summary_invoice_stage148_31.go](../../engines/summary_invoice_stage148_31.go)
- [engines/wholesale_reports_stage148_31_32.go](../../engines/wholesale_reports_stage148_31_32.go)
- [engines/wholesale_stage148_31_32.go](../../engines/wholesale_stage148_31_32.go)
- [internal/server/handlers_b2b_pricing.go](../../internal/server/handlers_b2b_pricing.go)
- [internal/server/handlers_bundles.go](../../internal/server/handlers_bundles.go)
- [internal/server/handlers_custom_orders.go](../../internal/server/handlers_custom_orders.go)
- [internal/server/handlers_oms_console.go](../../internal/server/handlers_oms_console.go)
- [internal/server/handlers_oms_freight.go](../../internal/server/handlers_oms_freight.go)
- [internal/server/handlers_oms_process.go](../../internal/server/handlers_oms_process.go)
- [internal/server/handlers_order_backorders.go](../../internal/server/handlers_order_backorders.go)
- [internal/server/handlers_order_mutations.go](../../internal/server/handlers_order_mutations.go)
- [internal/server/handlers_order_payments.go](../../internal/server/handlers_order_payments.go)
- [internal/server/handlers_orders.go](../../internal/server/handlers_orders.go)
- [internal/server/handlers_promise.go](../../internal/server/handlers_promise.go)
- [internal/server/handlers_returns.go](../../internal/server/handlers_returns.go)
- [internal/server/handlers_settlement_reconciliation.go](../../internal/server/handlers_settlement_reconciliation.go)
- [internal/server/handlers_shipping_package.go](../../internal/server/handlers_shipping_package.go)
- [internal/server/handlers_wholesale_stage148_31_32.go](../../internal/server/handlers_wholesale_stage148_31_32.go)
- [public/oms.css](../../public/oms.css)

</details>

#### Point of Sale

Cart → offer evaluation → GST → tender → GL posting → loyalty accrual, plus cash-drawer sessions, offline heartbeat and session close.

**Most connected symbols**

- `ResolvePOSQuote()` — [engines/pos_quote.go](../../engines/pos_quote.go#L326) · degree 81
- `finalizePOSCheckoutTx()` — [engines/pos_checkout.go](../../engines/pos_checkout.go#L189) · degree 61
- `FinalizePOSCheckout()` — [engines/pos_checkout.go](../../engines/pos_checkout.go#L46) · degree 49
- `CorrectPOSBill()` — [engines/pos_bill_correct.go](../../engines/pos_bill_correct.go#L357) · degree 33
- `OfferCartLine` — [engines/pos_offers.go](../../engines/pos_offers.go#L56) · degree 32
- `POSCartItemsFromQuote()` — [engines/sale_allocation.go](../../engines/sale_allocation.go#L188) · degree 30

**Wired to**

- → **Finance & General Ledger** — 198 relationships, 193 inferred
- → **Persistence & Migrations** — 133 relationships, 133 inferred
- → **Document Kernel** — 80 relationships, 80 inferred
- → **Tax & Statutory** — 63 relationships, 62 inferred
- → **Error & Message Catalog** — 59 relationships, 59 inferred
- → **CRM & Loyalty** — 57 relationships, 54 inferred
- → **Inventory & Planning** — 48 relationships, 40 inferred
- → **Tenancy, Packaging & Settings** — 47 relationships, 45 inferred
- ← **Cross-module API Handlers** — 70 relationships, 65 inferred
- ← **CRM & Loyalty** — 44 relationships, 40 inferred
- ← **Inventory & Planning** — 30 relationships, 29 inferred
- ← **Finance & General Ledger** — 26 relationships, 24 inferred
- ← **Orders & Fulfillment (OMS)** — 24 relationships, 23 inferred
- ← **Document Kernel** — 14 relationships, 14 inferred
- ← **Device Printing (PrintBridge)** — 11 relationships, 11 inferred
- ← **Tenancy, Packaging & Settings** — 8 relationships, 5 inferred

<details><summary>75 files</summary>

- [engines/command_idempotency.go](../../engines/command_idempotency.go)
- [engines/command_outbox_reconciliation.go](../../engines/command_outbox_reconciliation.go)
- [engines/command_spine.go](../../engines/command_spine.go)
- [engines/customer_advance.go](../../engines/customer_advance.go)
- [engines/day_end.go](../../engines/day_end.go)
- [engines/field_semantics.go](../../engines/field_semantics.go)
- [engines/pos_b2b.go](../../engines/pos_b2b.go)
- [engines/pos_batch_mrp.go](../../engines/pos_batch_mrp.go)
- [engines/pos_below_cost.go](../../engines/pos_below_cost.go)
- [engines/pos_bill_cancel.go](../../engines/pos_bill_cancel.go)
- [engines/pos_bill_correct.go](../../engines/pos_bill_correct.go)
- [engines/pos_bill_link.go](../../engines/pos_bill_link.go)
- [engines/pos_bill_number.go](../../engines/pos_bill_number.go)
- [engines/pos_bill_replace.go](../../engines/pos_bill_replace.go)
- [engines/pos_bought_together.go](../../engines/pos_bought_together.go)
- [engines/pos_cash_movements.go](../../engines/pos_cash_movements.go)
- [engines/pos_checkout.go](../../engines/pos_checkout.go)
- [engines/pos_customer_context.go](../../engines/pos_customer_context.go)
- [engines/pos_customers.go](../../engines/pos_customers.go)
- [engines/pos_discount_report.go](../../engines/pos_discount_report.go)
- [engines/pos_discount_types.go](../../engines/pos_discount_types.go)
- [engines/pos_duplicate_tender.go](../../engines/pos_duplicate_tender.go)
- [engines/pos_exchange.go](../../engines/pos_exchange.go)
- [engines/pos_held_bills.go](../../engines/pos_held_bills.go)
- [engines/pos_item_policy.go](../../engines/pos_item_policy.go)
- [engines/pos_lost_sales.go](../../engines/pos_lost_sales.go)
- [engines/pos_offer_approval.go](../../engines/pos_offer_approval.go)
- [engines/pos_offer_combine.go](../../engines/pos_offer_combine.go)
- [engines/pos_offer_coupons.go](../../engines/pos_offer_coupons.go)
- [engines/pos_offer_funding.go](../../engines/pos_offer_funding.go)
- [engines/pos_offer_gifts.go](../../engines/pos_offer_gifts.go)
- [engines/pos_offer_item_slabs.go](../../engines/pos_offer_item_slabs.go)
- [engines/pos_offer_limits.go](../../engines/pos_offer_limits.go)
- [engines/pos_offer_lists.go](../../engines/pos_offer_lists.go)
- [engines/pos_offer_near.go](../../engines/pos_offer_near.go)
- [engines/pos_offer_payment.go](../../engines/pos_offer_payment.go)
- [engines/pos_offer_reports.go](../../engines/pos_offer_reports.go)
- [engines/pos_offer_tryout.go](../../engines/pos_offer_tryout.go)
- [engines/pos_offer_types.go](../../engines/pos_offer_types.go)
- [engines/pos_offers.go](../../engines/pos_offers.go)
- [engines/pos_offline_backdate.go](../../engines/pos_offline_backdate.go)
- [engines/pos_offline_sales.go](../../engines/pos_offline_sales.go)
- [engines/pos_payment.go](../../engines/pos_payment.go)
- [engines/pos_quote.go](../../engines/pos_quote.go)
- [engines/pos_return_correct.go](../../engines/pos_return_correct.go)
- [engines/pos_sale_reconciliation.go](../../engines/pos_sale_reconciliation.go)
- [engines/pos_sales_change.go](../../engines/pos_sales_change.go)
- [engines/pos_sales_history.go](../../engines/pos_sales_history.go)
- [engines/pos_session.go](../../engines/pos_session.go)
- [engines/pos_store_day_vs_usual.go](../../engines/pos_store_day_vs_usual.go)
- [engines/pos_suggestions.go](../../engines/pos_suggestions.go)
- [engines/pos_tender_master.go](../../engines/pos_tender_master.go)
- [engines/pos_tenders.go](../../engines/pos_tenders.go)
- [engines/pos_till_patterns.go](../../engines/pos_till_patterns.go)
- [engines/pos_till_series.go](../../engines/pos_till_series.go)
- [engines/pos_upi_qr.go](../../engines/pos_upi_qr.go)
- [engines/returns_atomic.go](../../engines/returns_atomic.go)
- [engines/sale_allocation.go](../../engines/sale_allocation.go)
- [engines/sale_edit_history.go](../../engines/sale_edit_history.go)
- [engines/sales_incentives.go](../../engines/sales_incentives.go)
- [engines/sales_incentives_report.go](../../engines/sales_incentives_report.go)
- [engines/store_credit.go](../../engines/store_credit.go)
- [engines/stored_value.go](../../engines/stored_value.go)
- [engines/stored_value_breakage.go](../../engines/stored_value_breakage.go)
- [engines/stored_value_crypto.go](../../engines/stored_value_crypto.go)
- [internal/server/handlers_day_end.go](../../internal/server/handlers_day_end.go)
- [internal/server/handlers_pos_bill_copy.go](../../internal/server/handlers_pos_bill_copy.go)
- [internal/server/handlers_pos_bought_together.go](../../internal/server/handlers_pos_bought_together.go)
- [internal/server/handlers_pos_cash.go](../../internal/server/handlers_pos_cash.go)
- [internal/server/handlers_pos_customers.go](../../internal/server/handlers_pos_customers.go)
- [internal/server/handlers_pos_held.go](../../internal/server/handlers_pos_held.go)
- [internal/server/handlers_pos_loyalty.go](../../internal/server/handlers_pos_loyalty.go)
- [internal/server/handlers_pos_offers.go](../../internal/server/handlers_pos_offers.go)
- [internal/server/pos_lost_sales.go](../../internal/server/pos_lost_sales.go)
- [public/pos-suggest-more.js](../../public/pos-suggest-more.js)

</details>

#### Product Information (PIM)

Family/attribute framework, taxonomy, approval-gated content with versions and rollback, completeness scoring, media library, bulk edit and CSV round-trip, channel publish queue, and barcode/label printing. Stage 36.2 adds the task & workflow engine: assignable tasks with a terminal-state machine and an append-only comment thread, reusable task templates instantiated against a product group, and declarative table-driven workflow definitions whose runs advance on task completion against a closed condition vocabulary. Stage 36.5 adds declarative value-transform rules (a closed function vocabulary, applied by both the channel-publish and import paths); Stage 36.3 adds import depth on top of it: column-mapping templates, a scheduled directory scan, an inbound webhook, and variant-parent-aware preview. Stage 95 adds Design and Combination ID images (the PO's Images page, file-name matching) and each client's own S3-compatible image drive (hand-written SigV4) that every product image is read from and written to. Ask 168 adds category attribute rules, item merge, store range, markdowns, listing drift and the Myntra price harvester. Ask 413 adds AI product photos on the client's own OpenRouter account: drafts on the image drive, approved into the Main Image or Lifestyle role.

**Most connected symbols**

- `.delete()` — [engines/image_drive.go](../../engines/image_drive.go#L491) · degree 236
- `pimString()` — [engines/pim_tasks.go](../../engines/pim_tasks.go#L237) · degree 133
- `writeJSON()` — [internal/server/handlers_pim_data.go](../../internal/server/handlers_pim_data.go#L162) · degree 48
- `containsString()` — [engines/pim_tasks.go](../../engines/pim_tasks.go#L1087) · degree 44
- `importSheetRecords()` — [engines/product_sheet_import_stage146_5_4.go](../../engines/product_sheet_import_stage146_5_4.go#L126) · degree 33
- `scanRows()` — [engines/pim_value_rules.go](../../engines/pim_value_rules.go#L989) · degree 33

**Wired to**

- → **Persistence & Migrations** — 210 relationships, 210 inferred
- → **Error & Message Catalog** — 140 relationships, 140 inferred
- → **Document Kernel** — 131 relationships, 131 inferred
- → **Event Outbox & Async Job Runner** — 115 relationships, 100 inferred
- → **Procurement & Vendors** — 82 relationships, 80 inferred
- → **Logging, Alerting & Notifications** — 70 relationships, 70 inferred
- → **Tenancy, Packaging & Settings** — 59 relationships, 59 inferred
- → **Bulk Data I/O** — 44 relationships, 34 inferred
- ← **Event Outbox & Async Job Runner** — 58 relationships, 45 inferred
- ← **Procurement & Vendors** — 54 relationships, 54 inferred
- ← **Finance & General Ledger** — 52 relationships, 52 inferred
- ← **Inventory & Planning** — 46 relationships, 46 inferred
- ← **Cross-module API Handlers** — 38 relationships, 37 inferred
- ← **Document Kernel** — 34 relationships, 34 inferred
- ← **Channel Connectors** — 32 relationships, 28 inferred
- ← **Bulk Data I/O** — 32 relationships, 32 inferred

<details><summary>107 files</summary>

- [cmd/genattrlib/main.go](../../cmd/genattrlib/main.go)
- [engines/attribute_library.go](../../engines/attribute_library.go)
- [engines/attribute_library.json](../../engines/attribute_library.json)
- [engines/attribute_library_apply.go](../../engines/attribute_library_apply.go)
- [engines/attribute_library_rules.json](../../engines/attribute_library_rules.json)
- [engines/barcode_policy.go](../../engines/barcode_policy.go)
- [engines/image_drive.go](../../engines/image_drive.go)
- [engines/image_drive_copy.go](../../engines/image_drive_copy.go)
- [engines/owner_images.go](../../engines/owner_images.go)
- [engines/pim.go](../../engines/pim.go)
- [engines/pim_ai_photo_attempts.go](../../engines/pim_ai_photo_attempts.go)
- [engines/pim_ai_photo_cutout.go](../../engines/pim_ai_photo_cutout.go)
- [engines/pim_ai_photos.go](../../engines/pim_ai_photos.go)
- [engines/pim_assortment.go](../../engines/pim_assortment.go)
- [engines/pim_attribute_governance.go](../../engines/pim_attribute_governance.go)
- [engines/pim_attribute_types.go](../../engines/pim_attribute_types.go)
- [engines/pim_barcode.go](../../engines/pim_barcode.go)
- [engines/pim_barcode_length.go](../../engines/pim_barcode_length.go)
- [engines/pim_bulk.go](../../engines/pim_bulk.go)
- [engines/pim_catalog.go](../../engines/pim_catalog.go)
- [engines/pim_category_rules.go](../../engines/pim_category_rules.go)
- [engines/pim_channel_packs.go](../../engines/pim_channel_packs.go)
- [engines/pim_channel_template.go](../../engines/pim_channel_template.go)
- [engines/pim_content_assist.go](../../engines/pim_content_assist.go)
- [engines/pim_content_versions.go](../../engines/pim_content_versions.go)
- [engines/pim_dam.go](../../engines/pim_dam.go)
- [engines/pim_declaration_packs.go](../../engines/pim_declaration_packs.go)
- [engines/pim_declaration_packs.json](../../engines/pim_declaration_packs.json)
- [engines/pim_design_tags.go](../../engines/pim_design_tags.go)
- [engines/pim_design_values.go](../../engines/pim_design_values.go)
- [engines/pim_export_schedule.go](../../engines/pim_export_schedule.go)
- [engines/pim_export_template.go](../../engines/pim_export_template.go)
- [engines/pim_feed.go](../../engines/pim_feed.go)
- [engines/pim_group_conditions.go](../../engines/pim_group_conditions.go)
- [engines/pim_import_formula.go](../../engines/pim_import_formula.go)
- [engines/pim_import_schedule.go](../../engines/pim_import_schedule.go)
- [engines/pim_import_template.go](../../engines/pim_import_template.go)
- [engines/pim_item_lifecycle.go](../../engines/pim_item_lifecycle.go)
- [engines/pim_item_merge.go](../../engines/pim_item_merge.go)
- [engines/pim_listing_check.go](../../engines/pim_listing_check.go)
- [engines/pim_listing_drift.go](../../engines/pim_listing_drift.go)
- [engines/pim_markdown.go](../../engines/pim_markdown.go)
- [engines/pim_markdown_aged_stock.go](../../engines/pim_markdown_aged_stock.go)
- [engines/pim_market_harvest.go](../../engines/pim_market_harvest.go)
- [engines/pim_market_harvest_parse.go](../../engines/pim_market_harvest_parse.go)
- [engines/pim_media.go](../../engines/pim_media.go)
- [engines/pim_media_channel_order.go](../../engines/pim_media_channel_order.go)
- [engines/pim_photo_lighten.go](../../engines/pim_photo_lighten.go)
- [engines/pim_product_group_report.go](../../engines/pim_product_group_report.go)
- [engines/pim_product_groups.go](../../engines/pim_product_groups.go)
- [engines/pim_products.go](../../engines/pim_products.go)
- [engines/pim_property_map.go](../../engines/pim_property_map.go)
- [engines/pim_public_media.go](../../engines/pim_public_media.go)
- [engines/pim_publish.go](../../engines/pim_publish.go)
- [engines/pim_ready_templates.go](../../engines/pim_ready_templates.go)
- [engines/pim_ready_templates.json](../../engines/pim_ready_templates.json)
- [engines/pim_related.go](../../engines/pim_related.go)
- [engines/pim_reports.go](../../engines/pim_reports.go)
- [engines/pim_scheduled_item_changes.go](../../engines/pim_scheduled_item_changes.go)
- [engines/pim_slices.go](../../engines/pim_slices.go)
- [engines/pim_stewardship.go](../../engines/pim_stewardship.go)
- [engines/pim_supplier_portal.go](../../engines/pim_supplier_portal.go)
- [engines/pim_task_checklist.go](../../engines/pim_task_checklist.go)
- [engines/pim_task_reports.go](../../engines/pim_task_reports.go)
- [engines/pim_tasks.go](../../engines/pim_tasks.go)
- [engines/pim_taxonomy.go](../../engines/pim_taxonomy.go)
- [engines/pim_template_formula.go](../../engines/pim_template_formula.go)
- [engines/pim_transform.go](../../engines/pim_transform.go)
- [engines/pim_translation.go](../../engines/pim_translation.go)
- [engines/pim_value_rules.go](../../engines/pim_value_rules.go)
- [engines/pim_value_rules_run.go](../../engines/pim_value_rules_run.go)
- [engines/pim_workflow.go](../../engines/pim_workflow.go)
- [engines/product_sheet_import_stage146_5_4.go](../../engines/product_sheet_import_stage146_5_4.go)
- [engines/s3_sigv4.go](../../engines/s3_sigv4.go)
- [engines/sticker_document_source.go](../../engines/sticker_document_source.go)
- [engines/sticker_print_runs.go](../../engines/sticker_print_runs.go)
- [engines/stickers.go](../../engines/stickers.go)
- [internal/server/handlers_images.go](../../internal/server/handlers_images.go)
- [internal/server/handlers_pim_ai_photos.go](../../internal/server/handlers_pim_ai_photos.go)
- [internal/server/handlers_pim_category_rules.go](../../internal/server/handlers_pim_category_rules.go)
- [internal/server/handlers_pim_dam.go](../../internal/server/handlers_pim_dam.go)
- [internal/server/handlers_pim_data.go](../../internal/server/handlers_pim_data.go)
- [internal/server/handlers_pim_export.go](../../internal/server/handlers_pim_export.go)
- [internal/server/handlers_pim_groups.go](../../internal/server/handlers_pim_groups.go)
- [internal/server/handlers_pim_import_template.go](../../internal/server/handlers_pim_import_template.go)
- [internal/server/handlers_pim_item_merge.go](../../internal/server/handlers_pim_item_merge.go)
- [internal/server/handlers_pim_markdown_aged.go](../../internal/server/handlers_pim_markdown_aged.go)
- [internal/server/handlers_pim_market_harvest.go](../../internal/server/handlers_pim_market_harvest.go)
- [internal/server/handlers_pim_products.go](../../internal/server/handlers_pim_products.go)
- [internal/server/handlers_pim_quality.go](../../internal/server/handlers_pim_quality.go)
- [internal/server/handlers_pim_range.go](../../internal/server/handlers_pim_range.go)
- [internal/server/handlers_pim_stewardship.go](../../internal/server/handlers_pim_stewardship.go)
- [internal/server/handlers_pim_tasks.go](../../internal/server/handlers_pim_tasks.go)
- [internal/server/handlers_pim_templates.go](../../internal/server/handlers_pim_templates.go)
- [internal/server/handlers_pim_transform.go](../../internal/server/handlers_pim_transform.go)
- [internal/server/handlers_pim_value_rules.go](../../internal/server/handlers_pim_value_rules.go)
- [internal/server/handlers_product_sheet.go](../../internal/server/handlers_product_sheet.go)
- [internal/server/handlers_public_media.go](../../internal/server/handlers_public_media.go)
- [internal/server/handlers_sticker_runs.go](../../internal/server/handlers_sticker_runs.go)
- [public/pim-catalog-share.css](../../public/pim-catalog-share.css)
- [public/pim-catalog-share.html](../../public/pim-catalog-share.html)
- [public/pim-catalog-share.js](../../public/pim-catalog-share.js)
- [public/view-images.css](../../public/view-images.css)
- [public/view-market-harvest.css](../../public/view-market-harvest.css)
- [public/view-pim-ai-photos.css](../../public/view-pim-ai-photos.css)
- [public/view-pim-data.css](../../public/view-pim-data.css)
- [public/view-pim-products.css](../../public/view-pim-products.css)

</details>

#### CRM & Loyalty

Append-only loyalty points ledger with tiering, expiry and pending points, redemption security controls, and the Stage 101 CRM platform: one customer page and timeline, consent ledger and preference page, segments and lifecycle, the send gate every message passes, templates and senders (email, DLT SMS, WhatsApp Cloud), campaigns, journeys, feedback, tickets, WhatsApp inbox, voucher holds, referrals, clienteling, and the business-buyer pipeline; customer analytics and CRM reports; Meta ad accounts and their nightly ad results (ask 486).

**Most connected symbols**

- `crmSchema()` — [engines/crm_core.go](../../engines/crm_core.go#L426) · degree 139
- `crmErr()` — [engines/crm_core.go](../../engines/crm_core.go#L76) · degree 82
- `crmNotFound()` — [engines/crm_core.go](../../engines/crm_core.go#L80) · degree 46
- `crmOK()` — [internal/server/handlers_crm_platform.go](../../internal/server/handlers_crm_platform.go#L39) · degree 39
- `crmJSON()` — [engines/crm_core.go](../../engines/crm_core.go#L403) · degree 38
- `crmMethod()` — [internal/server/handlers_crm_platform.go](../../internal/server/handlers_crm_platform.go#L67) · degree 38

**Wired to**

- → **Document Kernel** — 129 relationships, 129 inferred
- → **Tenancy, Packaging & Settings** — 90 relationships, 87 inferred
- → **Persistence & Migrations** — 60 relationships, 60 inferred
- → **Procurement & Vendors** — 54 relationships, 54 inferred
- → **Finance & General Ledger** — 45 relationships, 35 inferred
- → **Logging, Alerting & Notifications** — 45 relationships, 45 inferred
- → **Point of Sale** — 44 relationships, 40 inferred
- → **Error & Message Catalog** — 38 relationships, 38 inferred
- ← **Point of Sale** — 57 relationships, 54 inferred
- ← **Channel Connectors** — 14 relationships, 13 inferred
- ← **Orders & Fulfillment (OMS)** — 14 relationships, 12 inferred
- ← **Finance & General Ledger** — 12 relationships, 11 inferred
- ← **Document Kernel** — 10 relationships, 10 inferred
- ← **Cross-module API Handlers** — 6 relationships, 6 inferred
- ← **Reporting Engine** — 6 relationships, 6 inferred
- ← **Identity, RBAC & MFA** — 5 relationships, 5 inferred

<details><summary>74 files</summary>

- [engines/campaign.go](../../engines/campaign.go)
- [engines/crm_analytics.go](../../engines/crm_analytics.go)
- [engines/crm_campaigns.go](../../engines/crm_campaigns.go)
- [engines/crm_clienteling.go](../../engines/crm_clienteling.go)
- [engines/crm_consent.go](../../engines/crm_consent.go)
- [engines/crm_core.go](../../engines/crm_core.go)
- [engines/crm_coupon_batch.go](../../engines/crm_coupon_batch.go)
- [engines/crm_coupon_rewards.go](../../engines/crm_coupon_rewards.go)
- [engines/crm_customer.go](../../engines/crm_customer.go)
- [engines/crm_customer_reports.go](../../engines/crm_customer_reports.go)
- [engines/crm_datasets.go](../../engines/crm_datasets.go)
- [engines/crm_events.go](../../engines/crm_events.go)
- [engines/crm_feedback.go](../../engines/crm_feedback.go)
- [engines/crm_first_touch.go](../../engines/crm_first_touch.go)
- [engines/crm_inbox.go](../../engines/crm_inbox.go)
- [engines/crm_insights.go](../../engines/crm_insights.go)
- [engines/crm_journey_check.go](../../engines/crm_journey_check.go)
- [engines/crm_journeys.go](../../engines/crm_journeys.go)
- [engines/crm_journeys_ready.go](../../engines/crm_journeys_ready.go)
- [engines/crm_lead_funnel.go](../../engines/crm_lead_funnel.go)
- [engines/crm_lifecycle.go](../../engines/crm_lifecycle.go)
- [engines/crm_loyalty_depth.go](../../engines/crm_loyalty_depth.go)
- [engines/crm_merge.go](../../engines/crm_merge.go)
- [engines/crm_meta_ads.go](../../engines/crm_meta_ads.go)
- [engines/crm_meta_campaign_sales.go](../../engines/crm_meta_campaign_sales.go)
- [engines/crm_meta_leads.go](../../engines/crm_meta_leads.go)
- [engines/crm_pipeline.go](../../engines/crm_pipeline.go)
- [engines/crm_providers.go](../../engines/crm_providers.go)
- [engines/crm_readiness.go](../../engines/crm_readiness.go)
- [engines/crm_referral_codes.go](../../engines/crm_referral_codes.go)
- [engines/crm_referral_till.go](../../engines/crm_referral_till.go)
- [engines/crm_reports.go](../../engines/crm_reports.go)
- [engines/crm_segments.go](../../engines/crm_segments.go)
- [engines/crm_send_gate.go](../../engines/crm_send_gate.go)
- [engines/crm_templates.go](../../engines/crm_templates.go)
- [engines/crm_tickets.go](../../engines/crm_tickets.go)
- [engines/crm_timeline.go](../../engines/crm_timeline.go)
- [engines/crm_worklist.go](../../engines/crm_worklist.go)
- [engines/loyalty.go](../../engines/loyalty.go)
- [engines/loyalty_admin.go](../../engines/loyalty_admin.go)
- [engines/loyalty_block.go](../../engines/loyalty_block.go)
- [engines/loyalty_bonus.go](../../engines/loyalty_bonus.go)
- [engines/loyalty_context.go](../../engines/loyalty_context.go)
- [engines/loyalty_earn.go](../../engines/loyalty_earn.go)
- [engines/loyalty_eligibility.go](../../engines/loyalty_eligibility.go)
- [engines/loyalty_occasion.go](../../engines/loyalty_occasion.go)
- [engines/loyalty_online.go](../../engines/loyalty_online.go)
- [engines/loyalty_overview.go](../../engines/loyalty_overview.go)
- [engines/loyalty_redemption_security.go](../../engines/loyalty_redemption_security.go)
- [engines/loyalty_returns.go](../../engines/loyalty_returns.go)
- [engines/loyalty_scheme.go](../../engines/loyalty_scheme.go)
- [engines/loyalty_tier_daily.go](../../engines/loyalty_tier_daily.go)
- [engines/loyalty_tier_spend.go](../../engines/loyalty_tier_spend.go)
- [engines/loyalty_tiering.go](../../engines/loyalty_tiering.go)
- [engines/loyalty_transfer.go](../../engines/loyalty_transfer.go)
- [engines/marketing_consent.go](../../engines/marketing_consent.go)
- [engines/quote_expiry.go](../../engines/quote_expiry.go)
- [engines/voucher_rules.go](../../engines/voucher_rules.go)
- [internal/server/handlers_crm.go](../../internal/server/handlers_crm.go)
- [internal/server/handlers_crm_analytics.go](../../internal/server/handlers_crm_analytics.go)
- [internal/server/handlers_crm_meta_ads.go](../../internal/server/handlers_crm_meta_ads.go)
- [internal/server/handlers_crm_platform.go](../../internal/server/handlers_crm_platform.go)
- [internal/server/handlers_crm_referral_codes.go](../../internal/server/handlers_crm_referral_codes.go)
- [internal/server/handlers_loyalty_admin.go](../../internal/server/handlers_loyalty_admin.go)
- [public/crm.css](../../public/crm.css)
- [public/f/f.js](../../public/f/f.js)
- [public/f/index.html](../../public/f/index.html)
- [public/p/bill.html](../../public/p/bill.html)
- [public/p/bill.js](../../public/p/bill.js)
- [public/p/index.html](../../public/p/index.html)
- [public/p/p.css](../../public/p/p.css)
- [public/p/p.js](../../public/p/p.js)
- [public/p/vendor.html](../../public/p/vendor.html)
- [public/p/vendor.js](../../public/p/vendor.js)

</details>

#### HR & Payroll

Employee records, attendance and leave, payroll runs and export, and the employee↔user access link. Ask 170 added positions, recruitment, exits, disciplinary cases, certificates, calibration, slab TDS / LWF / ECR / 24Q, benefits, salary revisions, holiday calendars and people analytics.

**Most connected symbols**

- `createEmployeeLogin()` — [internal/server/handlers_hr_people.go](../../internal/server/handlers_hr_people.go#L68) · degree 22
- `runPayrollOn()` — [engines/hr_payroll.go](../../engines/hr_payroll.go#L137) · degree 18
- `postPayslip()` — [engines/hr_payroll.go](../../engines/hr_payroll.go#L350) · degree 17
- `RunPayroll()` — [engines/hr_payroll.go](../../engines/hr_payroll.go#L105) · degree 16
- `RunPayrollForEveryone()` — [engines/hr_payroll_everyone.go](../../engines/hr_payroll_everyone.go#L34) · degree 16
- `AttendanceDay()` — [engines/hr_attendance_day.go](../../engines/hr_attendance_day.go#L186) · degree 14

**Wired to**

- → **Persistence & Migrations** — 49 relationships, 49 inferred
- → **Error & Message Catalog** — 41 relationships, 41 inferred
- → **Document Kernel** — 36 relationships, 36 inferred
- → **Identity, RBAC & MFA** — 36 relationships, 32 inferred
- → **Warehouse Management (WMS)** — 26 relationships, 26 inferred
- → **Event Outbox & Async Job Runner** — 23 relationships, 23 inferred
- → **Tenancy, Packaging & Settings** — 14 relationships, 14 inferred
- → **Finance & General Ledger** — 12 relationships, 12 inferred
- ← **Document Kernel** — 9 relationships, 9 inferred
- ← **Identity, RBAC & MFA** — 7 relationships, 6 inferred
- ← **Procurement & Vendors** — 4 relationships, 4 inferred
- ← **Fixed Assets, Service & Quality Management** — 3 relationships, 3 inferred
- ← **Cross-module API Handlers** — 2 relationships, 2 inferred
- ← **Approval Engine (maker-checker)** — 1 relationship, 1 inferred
- ← **Expense Management** — 1 relationship, 1 inferred
- ← **Finance & General Ledger** — 1 relationship, 1 inferred

<details><summary>24 files</summary>

- [engines/hr.go](../../engines/hr.go)
- [engines/hr_analytics.go](../../engines/hr_analytics.go)
- [engines/hr_appraisal_calibration.go](../../engines/hr_appraisal_calibration.go)
- [engines/hr_attendance_day.go](../../engines/hr_attendance_day.go)
- [engines/hr_benefits.go](../../engines/hr_benefits.go)
- [engines/hr_certificates.go](../../engines/hr_certificates.go)
- [engines/hr_ecr.go](../../engines/hr_ecr.go)
- [engines/hr_holiday_calendar.go](../../engines/hr_holiday_calendar.go)
- [engines/hr_journeys.go](../../engines/hr_journeys.go)
- [engines/hr_leave_balance.go](../../engines/hr_leave_balance.go)
- [engines/hr_payroll.go](../../engines/hr_payroll.go)
- [engines/hr_payroll_everyone.go](../../engines/hr_payroll_everyone.go)
- [engines/hr_people.go](../../engines/hr_people.go)
- [engines/hr_recruitment.go](../../engines/hr_recruitment.go)
- [engines/hr_salary_revision.go](../../engines/hr_salary_revision.go)
- [engines/hr_tax.go](../../engines/hr_tax.go)
- [engines/payroll_reconciliation.go](../../engines/payroll_reconciliation.go)
- [engines/person_department.go](../../engines/person_department.go)
- [internal/server/handlers_hr_day.go](../../internal/server/handlers_hr_day.go)
- [internal/server/handlers_hr_journeys.go](../../internal/server/handlers_hr_journeys.go)
- [internal/server/handlers_hr_payroll.go](../../internal/server/handlers_hr_payroll.go)
- [internal/server/handlers_hr_people.go](../../internal/server/handlers_hr_people.go)
- [internal/server/handlers_hr_tax_calibration.go](../../internal/server/handlers_hr_tax_calibration.go)
- [internal/server/handlers_hr_usability.go](../../internal/server/handlers_hr_usability.go)

</details>

#### Manufacturing & MRP

BOM, production orders (issue → receive), MRP netting, and production scheduling / subcontracting.

**Most connected symbols**

- `ReceiveJobWork()` — [engines/job_work.go](../../engines/job_work.go#L337) · degree 39
- `PlanMakeAndBill()` — [engines/manufacturing_bill.go](../../engines/manufacturing_bill.go#L62) · degree 24
- `SendJobWork()` — [engines/job_work.go](../../engines/job_work.go#L191) · degree 24
- `finishProductionQty()` — [engines/manufacturing_mrp.go](../../engines/manufacturing_mrp.go#L283) · degree 23
- `IssueProductionMaterial()` — [engines/manufacturing.go](../../engines/manufacturing.go#L183) · degree 21
- `MakeAndBill()` — [engines/manufacturing_bill.go](../../engines/manufacturing_bill.go#L166) · degree 16

**Wired to**

- → **Finance & General Ledger** — 34 relationships, 32 inferred
- → **Error & Message Catalog** — 29 relationships, 29 inferred
- → **Inventory & Planning** — 29 relationships, 26 inferred
- → **Persistence & Migrations** — 28 relationships, 28 inferred
- → **Procurement & Vendors** — 27 relationships, 25 inferred
- → **Document Kernel** — 17 relationships, 17 inferred
- → **Warehouse Management (WMS)** — 16 relationships, 16 inferred
- → **Logging, Alerting & Notifications** — 15 relationships, 15 inferred
- ← **Inventory & Planning** — 9 relationships, 9 inferred
- ← **Logging, Alerting & Notifications** — 4 relationships, 4 inferred
- ← **Device Printing (PrintBridge)** — 4 relationships, 4 inferred
- ← **Warehouse Management (WMS)** — 3 relationships, 2 inferred
- ← **Fixed Assets, Service & Quality Management** — 2 relationships, 2 inferred
- ← **Tenancy, Packaging & Settings** — 2 relationships, 2 inferred
- ← **Bulk Data I/O** — 1 relationship, 1 inferred
- ← **Document Kernel** — 1 relationship, 1 inferred

<details><summary>9 files</summary>

- [engines/job_work.go](../../engines/job_work.go)
- [engines/manufacturing.go](../../engines/manufacturing.go)
- [engines/manufacturing_bill.go](../../engines/manufacturing_bill.go)
- [engines/manufacturing_costing.go](../../engines/manufacturing_costing.go)
- [engines/manufacturing_mrp.go](../../engines/manufacturing_mrp.go)
- [engines/manufacturing_scheduling.go](../../engines/manufacturing_scheduling.go)
- [engines/production_bom_variance.go](../../engines/production_bom_variance.go)
- [internal/server/handlers_manufacturing.go](../../internal/server/handlers_manufacturing.go)
- [internal/server/handlers_material_plan.go](../../internal/server/handlers_material_plan.go)

</details>

#### Fixed Assets, Service & Quality Management

Capitalize → straight-line depreciate → transfer → dispose, with the asset register and its GL postings; service tickets (Draft→Assigned→InProgress→Resolved→Closed) and AMC service contracts with visit-entitlement tracking against those assets; and quality/maintenance - inspection plans, certificates of analysis (with batch quarantine on rejection), non-conformance/CAPA, and preventive maintenance schedules against those same assets. Ask 170 added leases, CWIP, impairment and revaluation, meters, maintenance cost, service SLAs, AQL sampling, lot genealogy and supplier SCARs.

**Most connected symbols**

- `.close()` — [engines/asset_tax_book.go](../../engines/asset_tax_book.go#L182) · degree 36
- `DisposeAssetWithGST()` — [engines/asset_depreciation.go](../../engines/asset_depreciation.go#L757) · degree 28
- `PreviewAssetSale()` — [engines/asset_depreciation.go](../../engines/asset_depreciation.go#L664) · degree 28
- `AdjustAsset()` — [engines/asset_adjustment.go](../../engines/asset_adjustment.go#L77) · degree 25
- `CapitalizeCWIPAssetWithGST()` — [engines/asset_cwip.go](../../engines/asset_cwip.go#L167) · degree 22
- `RecordInspectionResult()` — [engines/inspection_rules_stage148_33.go](../../engines/inspection_rules_stage148_33.go#L441) · degree 22

**Wired to**

- → **Procurement & Vendors** — 107 relationships, 107 inferred
- → **Finance & General Ledger** — 97 relationships, 96 inferred
- → **Document Kernel** — 93 relationships, 92 inferred
- → **Persistence & Migrations** — 74 relationships, 74 inferred
- → **Error & Message Catalog** — 63 relationships, 63 inferred
- → **Warehouse Management (WMS)** — 56 relationships, 56 inferred
- → **Event Outbox & Async Job Runner** — 49 relationships, 48 inferred
- → **Inventory & Planning** — 41 relationships, 39 inferred
- ← **Procurement & Vendors** — 18 relationships, 17 inferred
- ← **Inventory & Planning** — 16 relationships, 16 inferred
- ← **Finance & General Ledger** — 11 relationships, 11 inferred
- ← **Document Kernel** — 10 relationships, 10 inferred
- ← **Warehouse Management (WMS)** — 8 relationships, 8 inferred
- ← **CRM & Loyalty** — 7 relationships, 7 inferred
- ← **Logging, Alerting & Notifications** — 7 relationships, 7 inferred
- ← **HTTP Edge & Middleware** — 5 relationships, 5 inferred

<details><summary>40 files</summary>

- [engines/asset_adjustment.go](../../engines/asset_adjustment.go)
- [engines/asset_appreciation.go](../../engines/asset_appreciation.go)
- [engines/asset_control_reports.go](../../engines/asset_control_reports.go)
- [engines/asset_count.go](../../engines/asset_count.go)
- [engines/asset_cwip.go](../../engines/asset_cwip.go)
- [engines/asset_depreciation.go](../../engines/asset_depreciation.go)
- [engines/asset_depreciation_methods.go](../../engines/asset_depreciation_methods.go)
- [engines/asset_gst.go](../../engines/asset_gst.go)
- [engines/asset_items.go](../../engines/asset_items.go)
- [engines/asset_lease.go](../../engines/asset_lease.go)
- [engines/asset_lifecycle.go](../../engines/asset_lifecycle.go)
- [engines/asset_meter.go](../../engines/asset_meter.go)
- [engines/asset_tags.go](../../engines/asset_tags.go)
- [engines/asset_tax_book.go](../../engines/asset_tax_book.go)
- [engines/assets.go](../../engines/assets.go)
- [engines/inspection_dispose_stage148_33.go](../../engines/inspection_dispose_stage148_33.go)
- [engines/inspection_rules_stage148_33.go](../../engines/inspection_rules_stage148_33.go)
- [engines/maintenance_cost.go](../../engines/maintenance_cost.go)
- [engines/material_issue_asset.go](../../engines/material_issue_asset.go)
- [engines/quality_aql_sampling.go](../../engines/quality_aql_sampling.go)
- [engines/quality_calibration.go](../../engines/quality_calibration.go)
- [engines/quality_inspection.go](../../engines/quality_inspection.go)
- [engines/quality_lot_genealogy.go](../../engines/quality_lot_genealogy.go)
- [engines/quality_maintenance.go](../../engines/quality_maintenance.go)
- [engines/quality_supplier_scar.go](../../engines/quality_supplier_scar.go)
- [engines/service_desk.go](../../engines/service_desk.go)
- [engines/service_field_visit.go](../../engines/service_field_visit.go)
- [engines/service_knowledge_base.go](../../engines/service_knowledge_base.go)
- [engines/service_management.go](../../engines/service_management.go)
- [engines/service_sla.go](../../engines/service_sla.go)
- [engines/stock_age_inspection.go](../../engines/stock_age_inspection.go)
- [internal/server/handlers_asset_count.go](../../internal/server/handlers_asset_count.go)
- [internal/server/handlers_asset_depreciation.go](../../internal/server/handlers_asset_depreciation.go)
- [internal/server/handlers_asset_extras.go](../../internal/server/handlers_asset_extras.go)
- [internal/server/handlers_asset_tags.go](../../internal/server/handlers_asset_tags.go)
- [internal/server/handlers_inspection_stage148_33.go](../../internal/server/handlers_inspection_stage148_33.go)
- [internal/server/handlers_quality_maintenance.go](../../internal/server/handlers_quality_maintenance.go)
- [internal/server/handlers_quality_scar.go](../../internal/server/handlers_quality_scar.go)
- [internal/server/handlers_service_desk.go](../../internal/server/handlers_service_desk.go)
- [internal/server/handlers_service_management.go](../../internal/server/handlers_service_management.go)

</details>

#### Expense Management

Claim → verify → pay, reusing the approval engine and posting to the GL at payment; receipts are kept in the generic document-attachment store (sniffed types, size/count limits, readable by whoever can read the claim).

**Most connected symbols**

- `.Remove()` — [engines/media_store.go](../../engines/media_store.go#L144) · degree 20
- `newDocumentReadRule()` — [internal/server/handlers_attachments.go](../../internal/server/handlers_attachments.go#L46) · degree 16
- `AddAttachment()` — [engines/attachments.go](../../engines/attachments.go#L210) · degree 15
- `PayExpenseClaim()` — [engines/expense.go](../../engines/expense.go#L135) · degree 15
- `authorizeAttachmentParent()` — [internal/server/handlers_attachments.go](../../internal/server/handlers_attachments.go#L95) · degree 15
- `validateCardStatementLineSave()` — [engines/expense_corporate_card.go](../../engines/expense_corporate_card.go#L77) · degree 14

**Wired to**

- → **Error & Message Catalog** — 19 relationships, 19 inferred
- → **Persistence & Migrations** — 18 relationships, 18 inferred
- → **Document Kernel** — 13 relationships, 13 inferred
- → **Finance & General Ledger** — 11 relationships, 11 inferred
- → **Tenancy, Packaging & Settings** — 11 relationships, 11 inferred
- → **Warehouse Management (WMS)** — 8 relationships, 8 inferred
- → **Procurement & Vendors** — 7 relationships, 7 inferred
- → **Identity, RBAC & MFA** — 4 relationships, 3 inferred
- ← **Product Information (PIM)** — 7 relationships, 7 inferred
- ← **Tenancy, Packaging & Settings** — 7 relationships, 7 inferred
- ← **Document Kernel** — 6 relationships, 6 inferred
- ← **Bulk Data I/O** — 4 relationships, 4 inferred
- ← **Logging, Alerting & Notifications** — 4 relationships, 4 inferred
- ← **Cross-module API Handlers** — 3 relationships, 3 inferred
- ← **Procurement & Vendors** — 3 relationships, 3 inferred
- ← **Extension Platform** — 2 relationships, 2 inferred

<details><summary>10 files</summary>

- [engines/attachments.go](../../engines/attachments.go)
- [engines/expense.go](../../engines/expense.go)
- [engines/expense_advance.go](../../engines/expense_advance.go)
- [engines/expense_corporate_card.go](../../engines/expense_corporate_card.go)
- [engines/expense_limits.go](../../engines/expense_limits.go)
- [engines/expense_travel_request.go](../../engines/expense_travel_request.go)
- [engines/media_store.go](../../engines/media_store.go)
- [internal/server/handlers_attachments.go](../../internal/server/handlers_attachments.go)
- [internal/server/handlers_expense_advance.go](../../internal/server/handlers_expense_advance.go)
- [public/attachments-panel.js](../../public/attachments-panel.js)

</details>

#### Reporting Engine

The ReportDefinition/RegisterReport framework, the report registry and column profiles, background exports, and scheduled report delivery. Any new report plugs in here rather than getting its own endpoint. Also holds market intelligence (Stage 34): competitor price observations, the price-gap report and the undercut alert worker, which live here because the report is the whole point of the data. Stage 37.11 adds role dashboards on top: DashboardLayout (savable/role-shared tile sets over the same report catalog) and DashboardDigest (the ScheduledReport pattern applied to a whole layout). Ask (348.1/348.2, Reports › Ask) reads a typed question by rules, runs the closest catalog report as the asking user and adds the shipped industry notes - no AI model.

**Most connected symbols**

- `RegisterReport()` — [engines/report_registry.go](../../engines/report_registry.go#L271) · degree 145
- `dbQuery()` — [engines/report_catalog.go](../../engines/report_catalog.go#L88) · degree 77
- `catStr()` — [engines/report_catalog_common.go](../../engines/report_catalog_common.go#L16) · degree 58
- `RunReportContext()` — [engines/report_registry.go](../../engines/report_registry.go#L472) · degree 56
- `askQuery` — [engines/report_ask.go](../../engines/report_ask.go#L285) · degree 53
- `catNum()` — [engines/report_catalog.go](../../engines/report_catalog.go#L724) · degree 49

**Wired to**

- → **Persistence & Migrations** — 79 relationships, 79 inferred
- → **Identity, RBAC & MFA** — 64 relationships, 35 inferred
- → **Procurement & Vendors** — 62 relationships, 58 inferred
- → **Finance & General Ledger** — 61 relationships, 60 inferred
- → **Event Outbox & Async Job Runner** — 46 relationships, 44 inferred
- → **Error & Message Catalog** — 35 relationships, 35 inferred
- → **Tenancy, Packaging & Settings** — 33 relationships, 32 inferred
- → **Document Kernel** — 26 relationships, 26 inferred
- ← **Finance & General Ledger** — 41 relationships, 40 inferred
- ← **Inventory & Planning** — 41 relationships, 40 inferred
- ← **Warehouse Management (WMS)** — 36 relationships, 36 inferred
- ← **Procurement & Vendors** — 35 relationships, 30 inferred
- ← **Point of Sale** — 31 relationships, 31 inferred
- ← **CRM & Loyalty** — 23 relationships, 22 inferred
- ← **Logging, Alerting & Notifications** — 22 relationships, 20 inferred
- ← **Extension Platform** — 19 relationships, 16 inferred

<details><summary>63 files</summary>

- [cmd/gencatalog/main.go](../../cmd/gencatalog/main.go)
- [engines/control_totals.go](../../engines/control_totals.go)
- [engines/dashboard.go](../../engines/dashboard.go)
- [engines/dashboard_custom.go](../../engines/dashboard_custom.go)
- [engines/dashboard_datasets.go](../../engines/dashboard_datasets.go)
- [engines/dashboard_digest_html.go](../../engines/dashboard_digest_html.go)
- [engines/dashboard_digest_reports.go](../../engines/dashboard_digest_reports.go)
- [engines/dashboard_kpi_contract.go](../../engines/dashboard_kpi_contract.go)
- [engines/dashboard_sales.go](../../engines/dashboard_sales.go)
- [engines/kpi_live_confidence.go](../../engines/kpi_live_confidence.go)
- [engines/market_intelligence.go](../../engines/market_intelligence.go)
- [engines/payables_subledger.go](../../engines/payables_subledger.go)
- [engines/report_alerts.go](../../engines/report_alerts.go)
- [engines/report_ask.go](../../engines/report_ask.go)
- [engines/report_ask_brain.go](../../engines/report_ask_brain.go)
- [engines/report_ask_client_ai.go](../../engines/report_ask_client_ai.go)
- [engines/report_ask_hints.go](../../engines/report_ask_hints.go)
- [engines/report_ask_industry.json](../../engines/report_ask_industry.json)
- [engines/report_ask_reading.go](../../engines/report_ask_reading.go)
- [engines/report_ask_words.go](../../engines/report_ask_words.go)
- [engines/report_barcode_current.go](../../engines/report_barcode_current.go)
- [engines/report_catalog.go](../../engines/report_catalog.go)
- [engines/report_catalog_accounting.go](../../engines/report_catalog_accounting.go)
- [engines/report_catalog_common.go](../../engines/report_catalog_common.go)
- [engines/report_catalog_controls.go](../../engines/report_catalog_controls.go)
- [engines/report_catalog_coverage.go](../../engines/report_catalog_coverage.go)
- [engines/report_catalog_expense_hr.go](../../engines/report_catalog_expense_hr.go)
- [engines/report_catalog_inventory.go](../../engines/report_catalog_inventory.go)
- [engines/report_catalog_mfg_wms.go](../../engines/report_catalog_mfg_wms.go)
- [engines/report_catalog_mis_admin.go](../../engines/report_catalog_mis_admin.go)
- [engines/report_catalog_oms_pim_crm.go](../../engines/report_catalog_oms_pim_crm.go)
- [engines/report_catalog_procurement.go](../../engines/report_catalog_procurement.go)
- [engines/report_catalog_sales.go](../../engines/report_catalog_sales.go)
- [engines/report_catalog_spec_generated.go](../../engines/report_catalog_spec_generated.go)
- [engines/report_catalog_transfer_gst.go](../../engines/report_catalog_transfer_gst.go)
- [engines/report_column_filters.go](../../engines/report_column_filters.go)
- [engines/report_definitions.go](../../engines/report_definitions.go)
- [engines/report_definitions_store.go](../../engines/report_definitions_store.go)
- [engines/report_export.go](../../engines/report_export.go)
- [engines/report_hidden_data.go](../../engines/report_hidden_data.go)
- [engines/report_item_columns.go](../../engines/report_item_columns.go)
- [engines/report_jobs.go](../../engines/report_jobs.go)
- [engines/report_kpi_contract.go](../../engines/report_kpi_contract.go)
- [engines/report_questions.go](../../engines/report_questions.go)
- [engines/report_register_builder.go](../../engines/report_register_builder.go)
- [engines/report_registry.go](../../engines/report_registry.go)
- [engines/report_role_access.go](../../engines/report_role_access.go)
- [engines/report_schedule_form.go](../../engines/report_schedule_form.go)
- [engines/report_schedule_view.go](../../engines/report_schedule_view.go)
- [engines/report_store_scope.go](../../engines/report_store_scope.go)
- [engines/reports.go](../../engines/reports.go)
- [engines/reports_operations.go](../../engines/reports_operations.go)
- [engines/scheduled_reports.go](../../engines/scheduled_reports.go)
- [engines/transaction_controls.go](../../engines/transaction_controls.go)
- [internal/server/handlers_dashboard.go](../../internal/server/handlers_dashboard.go)
- [internal/server/handlers_dashboards_custom.go](../../internal/server/handlers_dashboards_custom.go)
- [internal/server/handlers_report_ask.go](../../internal/server/handlers_report_ask.go)
- [internal/server/handlers_report_engine.go](../../internal/server/handlers_report_engine.go)
- [internal/server/handlers_report_schedules.go](../../internal/server/handlers_report_schedules.go)
- [public/charts.js](../../public/charts.js)
- [public/dashboards.css](../../public/dashboards.css)
- [public/view-ask.css](../../public/view-ask.css)
- [public/view-ask.js](../../public/view-ask.js)

</details>

#### Shipping & Logistics

Courier serviceability, logistics booking, provider adapters and encrypted credentials, real AWB/pickup/cancellation calls, rate shopping, PDF/Code128 shipping labels, signed tracking webhooks, manifests, handover, and NDR/RTO handling.

**Most connected symbols**

- `AllocateCourierAWB()` — [engines/courier.go](../../engines/courier.go#L167) · degree 25
- `courierDataString()` — [engines/courier.go](../../engines/courier.go#L122) · degree 25
- `CreateLogisticsBooking()` — [engines/marketplace.go](../../engines/marketplace.go#L106) · degree 24
- `ScheduleCourierPickup()` — [engines/courier.go](../../engines/courier.go#L285) · degree 24
- `fetchLogisticsBooking()` — [engines/marketplace.go](../../engines/marketplace.go#L276) · degree 20
- `fetchEasyShipLabelJob()` — [engines/courier_amazon_easyship.go](../../engines/courier_amazon_easyship.go#L518) · degree 19

**Wired to**

- → **Channel Connectors** — 35 relationships, 34 inferred
- → **Orders & Fulfillment (OMS)** — 23 relationships, 23 inferred
- → **Extension Platform** — 20 relationships, 20 inferred
- → **Persistence & Migrations** — 18 relationships, 18 inferred
- → **Logging, Alerting & Notifications** — 17 relationships, 17 inferred
- → **Document Kernel** — 14 relationships, 14 inferred
- → **Error & Message Catalog** — 13 relationships, 13 inferred
- → **Event Outbox & Async Job Runner** — 8 relationships, 7 inferred
- ← **Orders & Fulfillment (OMS)** — 19 relationships, 19 inferred
- ← **Logging, Alerting & Notifications** — 15 relationships, 15 inferred
- ← **Channel Connectors** — 6 relationships, 6 inferred
- ← **Device Printing (PrintBridge)** — 3 relationships, 3 inferred

<details><summary>9 files</summary>

- [engines/courier.go](../../engines/courier.go)
- [engines/courier_adapters.go](../../engines/courier_adapters.go)
- [engines/courier_amazon_easyship.go](../../engines/courier_amazon_easyship.go)
- [engines/courier_booking_guard.go](../../engines/courier_booking_guard.go)
- [engines/courier_send.go](../../engines/courier_send.go)
- [engines/courier_step_guard.go](../../engines/courier_step_guard.go)
- [engines/marketplace.go](../../engines/marketplace.go)
- [engines/shipping_label_pdf.go](../../engines/shipping_label_pdf.go)
- [internal/server/handlers_courier.go](../../internal/server/handlers_courier.go)

</details>

#### Bulk Data I/O

BulkImportCSV — the shared CSV import path (validation, error rows, formula-injection sanitisation) every line-item upload in the system is expected to reuse — plus resuming a job from its kept failed rows (Stage 55.11), staged imports of up to 1 crore rows sent as resumable uploads and read, checked and committed by a background job in resumable slices (297.2), a column map that reads another system's export by its headers and cells (419.2, 419.3), Migration (419.4-419.9): one upload of another system's export, its source and each part's record type recognised, missing masters made first and every part loaded in order, and the Setup Workbook (Stage 128): a whole organisation's setup from one Excel file, previewed, then applied row by row through each screen's own handler.

**Most connected symbols**

- `healQuerier` — [engines/data_healer.go](../../engines/data_healer.go#L83) · degree 67
- `swNorm()` — [internal/server/setup_workbook.go](../../internal/server/setup_workbook.go#L100) · degree 48
- `importBatch()` — [engines/import.go](../../engines/import.go#L821) · degree 47
- `BulkImportCSV()` — [engines/import.go](../../engines/import.go#L139) · degree 41
- `importBatchErr()` — [engines/import_staging.go](../../engines/import_staging.go#L193) · degree 35
- `swText()` — [internal/server/setup_workbook.go](../../internal/server/setup_workbook.go#L145) · degree 35

**Wired to**

- → **Document Kernel** — 107 relationships, 89 inferred
- → **Error & Message Catalog** — 60 relationships, 60 inferred
- → **Persistence & Migrations** — 53 relationships, 53 inferred
- → **Finance & General Ledger** — 35 relationships, 35 inferred
- → **Identity, RBAC & MFA** — 35 relationships, 33 inferred
- → **Product Information (PIM)** — 32 relationships, 32 inferred
- → **Tenancy, Packaging & Settings** — 30 relationships, 26 inferred
- → **Procurement & Vendors** — 26 relationships, 26 inferred
- ← **Procurement & Vendors** — 85 relationships, 76 inferred
- ← **Product Information (PIM)** — 44 relationships, 34 inferred
- ← **Finance & General Ledger** — 41 relationships, 39 inferred
- ← **Cross-module API Handlers** — 33 relationships, 32 inferred
- ← **Document Kernel** — 10 relationships, 4 inferred
- ← **Inventory & Planning** — 9 relationships, 6 inferred
- ← **Point of Sale** — 6 relationships, 5 inferred
- ← **Orders & Fulfillment (OMS)** — 5 relationships, 4 inferred

<details><summary>46 files</summary>

- [engines/csv_safe_export.go](../../engines/csv_safe_export.go)
- [engines/data_healer.go](../../engines/data_healer.go)
- [engines/data_healer_barcode_length.go](../../engines/data_healer_barcode_length.go)
- [engines/data_healer_bin_code.go](../../engines/data_healer_bin_code.go)
- [engines/data_healer_cashier_customers.go](../../engines/data_healer_cashier_customers.go)
- [engines/data_healer_company_items.go](../../engines/data_healer_company_items.go)
- [engines/data_healer_discount_types.go](../../engines/data_healer_discount_types.go)
- [engines/data_healer_grni.go](../../engines/data_healer_grni.go)
- [engines/data_healer_item_alias.go](../../engines/data_healer_item_alias.go)
- [engines/data_healer_ledger_location.go](../../engines/data_healer_ledger_location.go)
- [engines/data_healer_location_level.go](../../engines/data_healer_location_level.go)
- [engines/data_healer_master_ids.go](../../engines/data_healer_master_ids.go)
- [engines/data_healer_mrp_batches.go](../../engines/data_healer_mrp_batches.go)
- [engines/data_healer_order_route.go](../../engines/data_healer_order_route.go)
- [engines/data_healer_own_design.go](../../engines/data_healer_own_design.go)
- [engines/data_healer_pim_products.go](../../engines/data_healer_pim_products.go)
- [engines/data_healer_printer_name.go](../../engines/data_healer_printer_name.go)
- [engines/data_healer_rename.go](../../engines/data_healer_rename.go)
- [engines/data_healer_staff_requests.go](../../engines/data_healer_staff_requests.go)
- [engines/data_quality_queue.go](../../engines/data_quality_queue.go)
- [engines/field_help.go](../../engines/field_help.go)
- [engines/import.go](../../engines/import.go)
- [engines/import_column_match.go](../../engines/import_column_match.go)
- [engines/import_controls.go](../../engines/import_controls.go)
- [engines/import_declared_totals.go](../../engines/import_declared_totals.go)
- [engines/import_dictionary.go](../../engines/import_dictionary.go)
- [engines/import_file_retention.go](../../engines/import_file_retention.go)
- [engines/import_load_order.go](../../engines/import_load_order.go)
- [engines/import_lookup.go](../../engines/import_lookup.go)
- [engines/import_migration.go](../../engines/import_migration.go)
- [engines/import_migration_history.go](../../engines/import_migration_history.go)
- [engines/import_migration_presets.go](../../engines/import_migration_presets.go)
- [engines/import_resume.go](../../engines/import_resume.go)
- [engines/import_staging.go](../../engines/import_staging.go)
- [engines/import_staging_bulk.go](../../engines/import_staging_bulk.go)
- [engines/import_upload_resumable.go](../../engines/import_upload_resumable.go)
- [engines/import_value_read.go](../../engines/import_value_read.go)
- [engines/setup_workbook.go](../../engines/setup_workbook.go)
- [engines/xlsx_reader.go](../../engines/xlsx_reader.go)
- [internal/server/handlers_data_healer.go](../../internal/server/handlers_data_healer.go)
- [internal/server/handlers_import_migration.go](../../internal/server/handlers_import_migration.go)
- [internal/server/handlers_import_migration_history.go](../../internal/server/handlers_import_migration_history.go)
- [internal/server/handlers_import_resume.go](../../internal/server/handlers_import_resume.go)
- [internal/server/handlers_import_staging.go](../../internal/server/handlers_import_staging.go)
- [internal/server/setup_workbook.go](../../internal/server/setup_workbook.go)
- [internal/server/setup_workbook_build.go](../../internal/server/setup_workbook_build.go)

</details>

### Peripheral Nerves — Integrations

*Contact with the outside world: storefronts, payment terminals, marketing clouds, third-party extensions.*

#### Channel Connectors

Channel connector SDK and operations: public-contract Amazon, Flipkart and WooCommerce adapters; negotiated-path Indian marketplace and quick-commerce adapters; existing Shopify / BigCommerce / Magento clients; encrypted credentials, order/ATS/status sync, SKU exceptions, health, inbound webhook verification, plus Unicommerce, Pine Labs and CleverTap integrations.

**Most connected symbols**

- `doConnectorRequest()` — [engines/connector_http.go](../../engines/connector_http.go#L33) · degree 43
- `SaveChannelCredential()` — [engines/channel_credentials.go](../../engines/channel_credentials.go#L57) · degree 33
- `LoadShopifyChannel()` — [engines/shopify_sync.go](../../engines/shopify_sync.go#L113) · degree 32
- `connectorJSONRequest()` — [engines/connector_sdk.go](../../engines/connector_sdk.go#L192) · degree 32
- `LoadChannelRuntimeConfig()` — [engines/channel_sync.go](../../engines/channel_sync.go#L98) · degree 28
- `shopifySDKConnector` — [engines/connector_shopify_sdk.go](../../engines/connector_shopify_sdk.go#L30) · degree 27

**Wired to**

- → **Error & Message Catalog** — 91 relationships, 91 inferred
- → **Persistence & Migrations** — 80 relationships, 80 inferred
- → **Event Outbox & Async Job Runner** — 58 relationships, 54 inferred
- → **Logging, Alerting & Notifications** — 48 relationships, 48 inferred
- → **Orders & Fulfillment (OMS)** — 42 relationships, 38 inferred
- → **Identity, RBAC & MFA** — 32 relationships, 32 inferred
- → **Product Information (PIM)** — 32 relationships, 28 inferred
- → **Procurement & Vendors** — 31 relationships, 29 inferred
- ← **Shipping & Logistics** — 35 relationships, 34 inferred
- ← **Product Information (PIM)** — 29 relationships, 24 inferred
- ← **Orders & Fulfillment (OMS)** — 21 relationships, 20 inferred
- ← **CRM & Loyalty** — 10 relationships, 8 inferred
- ← **Logging, Alerting & Notifications** — 8 relationships, 7 inferred
- ← **Finance & General Ledger** — 7 relationships, 7 inferred
- ← **HTTP Edge & Middleware** — 5 relationships, 5 inferred
- ← **Tax & Statutory** — 5 relationships, 5 inferred

<details><summary>45 files</summary>

- [engines/channel_credentials.go](../../engines/channel_credentials.go)
- [engines/channel_fba.go](../../engines/channel_fba.go)
- [engines/channel_file.go](../../engines/channel_file.go)
- [engines/channel_listings.go](../../engines/channel_listings.go)
- [engines/channel_online_selling.go](../../engines/channel_online_selling.go)
- [engines/channel_order_status.go](../../engines/channel_order_status.go)
- [engines/channel_orders.go](../../engines/channel_orders.go)
- [engines/channel_sync.go](../../engines/channel_sync.go)
- [engines/channel_sync_alerts.go](../../engines/channel_sync_alerts.go)
- [engines/channel_sync_guard.go](../../engines/channel_sync_guard.go)
- [engines/clevertap.go](../../engines/clevertap.go)
- [engines/connector.go](../../engines/connector.go)
- [engines/connector_amazon_feed.go](../../engines/connector_amazon_feed.go)
- [engines/connector_amazon_flipkart.go](../../engines/connector_amazon_flipkart.go)
- [engines/connector_amazon_listing.go](../../engines/connector_amazon_listing.go)
- [engines/connector_bigcommerce.go](../../engines/connector_bigcommerce.go)
- [engines/connector_credential_list.go](../../engines/connector_credential_list.go)
- [engines/connector_disconnect.go](../../engines/connector_disconnect.go)
- [engines/connector_http.go](../../engines/connector_http.go)
- [engines/connector_magento.go](../../engines/connector_magento.go)
- [engines/connector_partner_channels.go](../../engines/connector_partner_channels.go)
- [engines/connector_sdk.go](../../engines/connector_sdk.go)
- [engines/connector_setup.go](../../engines/connector_setup.go)
- [engines/connector_shopify.go](../../engines/connector_shopify.go)
- [engines/connector_shopify_sdk.go](../../engines/connector_shopify_sdk.go)
- [engines/connector_unicommerce.go](../../engines/connector_unicommerce.go)
- [engines/connector_zz_legacy_sdk.go](../../engines/connector_zz_legacy_sdk.go)
- [engines/credential_meta.go](../../engines/credential_meta.go)
- [engines/pinelabs.go](../../engines/pinelabs.go)
- [engines/shopify_crm_push.go](../../engines/shopify_crm_push.go)
- [engines/shopify_locations.go](../../engines/shopify_locations.go)
- [engines/shopify_modules.go](../../engines/shopify_modules.go)
- [engines/shopify_order_move.go](../../engines/shopify_order_move.go)
- [engines/shopify_pim_content.go](../../engines/shopify_pim_content.go)
- [engines/shopify_price_job.go](../../engines/shopify_price_job.go)
- [engines/shopify_relations.go](../../engines/shopify_relations.go)
- [engines/shopify_sync.go](../../engines/shopify_sync.go)
- [engines/unicommerce.go](../../engines/unicommerce.go)
- [engines/webhook_verify.go](../../engines/webhook_verify.go)
- [internal/server/handlers_channel_connectors.go](../../internal/server/handlers_channel_connectors.go)
- [internal/server/handlers_channel_files.go](../../internal/server/handlers_channel_files.go)
- [internal/server/handlers_channel_listings.go](../../internal/server/handlers_channel_listings.go)
- [internal/server/handlers_channel_online.go](../../internal/server/handlers_channel_online.go)
- [internal/server/handlers_integrations_admin.go](../../internal/server/handlers_integrations_admin.go)
- [internal/server/handlers_shopify.go](../../internal/server/handlers_shopify.go)

</details>

#### Device Printing (PrintBridge)

Silent one-click printing to named OS printers via PrintBridge, the print agent on each packing PC (it speaks the QZ Tray protocol). RSA request signing (the agent verifies SHA512withRSA over a SHA-256 hex string), the Printer Master's OS-name/role/language mapping, ZPL/TSPL/ESC-POS command generation, and byte-for-byte pass-through of marketplace-issued label PDFs. Also the Sticker Studio (Stage 58): the browser-side sticker engine that renders every label at printer DPI into TSPL/ZPL bitmaps or the print dialog, and the full-screen label designer. Stage 63: designed transaction prints (PO, Vendor PO, GRN, transfers, debit/credit notes) - the trade-docs page renderer and print window, and the Print Template Studio. Stage 98: every print's lines as CSV / Excel, the print as a PDF made in the browser, the PDF emailed to the other party, and each computer's own printer per kind of print (chosen once, kept on the server). Stage 88.4: one Templates page, module by module. Stage 137: each printer's sticker preset (the roll loaded wins over template rules; shift, darkness, speed; Test alignment, Calibrate roll), and the PrintBridge installer the ERP serves, with the printbridge: wake link.

**Most connected symbols**

- `BuildPrintDocumentAs()` — [engines/print_documents.go](../../engines/print_documents.go#L522) · degree 68
- `truncateRunes()` — [engines/print_agent_payload.go](../../engines/print_agent_payload.go#L401) · degree 42
- `BuildReceiptPayload()` — [engines/print_agent_payload.go](../../engines/print_agent_payload.go#L604) · degree 29
- `printTransactionDocument()` — [public/trade-docs.js](../../public/trade-docs.js#L1342) · degree 29
- `refresh()` — [public/sticker-studio.js](../../public/sticker-studio.js#L517) · degree 27
- `mount()` — [public/sticker-studio.js](../../public/sticker-studio.js#L326) · degree 26

**Wired to**

- → **Procurement & Vendors** — 79 relationships, 76 inferred
- → **Document Kernel** — 47 relationships, 47 inferred
- → **Tax & Statutory** — 32 relationships, 32 inferred
- → **Persistence & Migrations** — 31 relationships, 31 inferred
- → **Tenancy, Packaging & Settings** — 30 relationships, 30 inferred
- → **Warehouse Management (WMS)** — 25 relationships, 25 inferred
- → **SPA Shell** — 24 relationships, 24 inferred
- → **Product Information (PIM)** — 22 relationships, 17 inferred
- ← **Procurement & Vendors** — 29 relationships, 26 inferred
- ← **SPA Shell** — 27 relationships, 27 inferred
- ← **Tax & Statutory** — 25 relationships, 20 inferred
- ← **Bulk Data I/O** — 24 relationships, 8 inferred
- ← **Event Outbox & Async Job Runner** — 17 relationships, 17 inferred
- ← **Product Information (PIM)** — 16 relationships, 16 inferred
- ← **CRM & Loyalty** — 14 relationships, 14 inferred
- ← **Reporting Engine** — 11 relationships, 11 inferred

<details><summary>42 files</summary>

- [cmd/printcert/main.go](../../cmd/printcert/main.go)
- [engines/document_mail.go](../../engines/document_mail.go)
- [engines/print_agent.go](../../engines/print_agent.go)
- [engines/print_agent_payload.go](../../engines/print_agent_payload.go)
- [engines/print_documents.go](../../engines/print_documents.go)
- [engines/print_export.go](../../engines/print_export.go)
- [engines/print_generic.go](../../engines/print_generic.go)
- [engines/print_history.go](../../engines/print_history.go)
- [engines/print_issue.go](../../engines/print_issue.go)
- [engines/print_profiles.go](../../engines/print_profiles.go)
- [engines/print_profiles_rest.go](../../engines/print_profiles_rest.go)
- [engines/print_shapes.go](../../engines/print_shapes.go)
- [engines/print_shapes_more.go](../../engines/print_shapes_more.go)
- [engines/print_templates.go](../../engines/print_templates.go)
- [engines/printer_choice.go](../../engines/printer_choice.go)
- [engines/sticker_printer_preset.go](../../engines/sticker_printer_preset.go)
- [engines/xlsx_writer.go](../../engines/xlsx_writer.go)
- [internal/server/handlers_print_agent.go](../../internal/server/handlers_print_agent.go)
- [internal/server/handlers_print_history.go](../../internal/server/handlers_print_history.go)
- [public/downloads/printbridge-update.json](../../public/downloads/printbridge-update.json)
- [public/downloads/printbridge-version.txt](../../public/downloads/printbridge-version.txt)
- [public/print-agent-flow.js](../../public/print-agent-flow.js)
- [public/print-agent-flow.test.mjs](../../public/print-agent-flow.test.mjs)
- [public/print-agent.js](../../public/print-agent.js)
- [public/print-agent.test.mjs](../../public/print-agent.test.mjs)
- [public/print-align.js](../../public/print-align.js)
- [public/print-align.test.mjs](../../public/print-align.test.mjs)
- [public/print-check.js](../../public/print-check.js)
- [public/print-pdf.js](../../public/print-pdf.js)
- [public/print-pdf.test.mjs](../../public/print-pdf.test.mjs)
- [public/print-routing.js](../../public/print-routing.js)
- [public/print-routing.test.mjs](../../public/print-routing.test.mjs)
- [public/print-template-studio.js](../../public/print-template-studio.js)
- [public/sticker-engine.js](../../public/sticker-engine.js)
- [public/sticker-run.js](../../public/sticker-run.js)
- [public/sticker-run.test.mjs](../../public/sticker-run.test.mjs)
- [public/sticker-studio.css](../../public/sticker-studio.css)
- [public/sticker-studio.js](../../public/sticker-studio.js)
- [public/templates-page.js](../../public/templates-page.js)
- [public/trade-docs.css](../../public/trade-docs.css)
- [public/trade-docs.js](../../public/trade-docs.js)
- [public/trade-docs.test.mjs](../../public/trade-docs.test.mjs)

</details>

#### Extension Platform

Scoped external identities: read-only extension tokens plus durable digest-only public API credentials; module keys that act as their owner across records, actions, reports, per-key webhooks and a per-key OpenAPI 3.1 spec (ask 224, 205.x), with their screen, docs and developer-link pages, and the docs as a PDF (internal/pdftext, ask 341); the patch/bug intake worker (which never mutates tenant state by construction), and the standalone third-party SDK contract.

**Most connected symbols**

- `New()` — [internal/pdftext/pdf_writer.go](../../internal/pdftext/pdf_writer.go#L98) · degree 232
- `tenantIDForSchema()` — [engines/patchintake.go](../../engines/patchintake.go#L165) · degree 63
- `publicAPIMiddleware()` — [internal/server/middleware_public_api.go](../../internal/server/middleware_public_api.go#L104) · degree 39
- `apiAccessActor()` — [internal/server/handlers_api_access.go](../../internal/server/handlers_api_access.go#L21) · degree 37
- `apiAccessJSON()` — [internal/server/handlers_api_access.go](../../internal/server/handlers_api_access.go#L27) · degree 32
- `.lines()` — [internal/pdftext/pdf_writer.go](../../internal/pdftext/pdf_writer.go#L255) · degree 27

**Wired to**

- → **Error & Message Catalog** — 97 relationships, 97 inferred
- → **Persistence & Migrations** — 80 relationships, 80 inferred
- → **Identity, RBAC & MFA** — 40 relationships, 38 inferred
- → **Logging, Alerting & Notifications** — 32 relationships, 32 inferred
- → **Event Outbox & Async Job Runner** — 26 relationships, 24 inferred
- → **Tenancy, Packaging & Settings** — 23 relationships, 23 inferred
- → **Reporting Engine** — 19 relationships, 16 inferred
- → **HTTP Edge & Middleware** — 17 relationships, 17 inferred
- ← **Warehouse Management (WMS)** — 36 relationships, 36 inferred
- ← **Tenancy, Packaging & Settings** — 23 relationships, 23 inferred
- ← **Event Outbox & Async Job Runner** — 22 relationships, 22 inferred
- ← **CRM & Loyalty** — 21 relationships, 21 inferred
- ← **Shipping & Logistics** — 20 relationships, 20 inferred
- ← **Identity, RBAC & MFA** — 18 relationships, 18 inferred
- ← **HTTP Edge & Middleware** — 16 relationships, 16 inferred
- ← **Security Baseline & Attack Surface** — 16 relationships, 16 inferred

<details><summary>47 files</summary>

- [engines/addons.go](../../engines/addons.go)
- [engines/addons_notes.go](../../engines/addons_notes.go)
- [engines/ai_access_stage148_37.go](../../engines/ai_access_stage148_37.go)
- [engines/api_access_doctypes.go](../../engines/api_access_doctypes.go)
- [engines/api_access_extras.go](../../engines/api_access_extras.go)
- [engines/api_access_keys.go](../../engines/api_access_keys.go)
- [engines/api_credential_policy.go](../../engines/api_credential_policy.go)
- [engines/extensions.go](../../engines/extensions.go)
- [engines/oauth_client_credentials.go](../../engines/oauth_client_credentials.go)
- [engines/patchintake.go](../../engines/patchintake.go)
- [engines/public_api_credentials.go](../../engines/public_api_credentials.go)
- [engines/public_api_runtime.go](../../engines/public_api_runtime.go)
- [engines/public_api_v1.go](../../engines/public_api_v1.go)
- [extension-sdk/README.md](../../extension-sdk/README.md)
- [extension-sdk/addon-manifest.example.json](../../extension-sdk/addon-manifest.example.json)
- [extension-sdk/addon-manifest.schema.json](../../extension-sdk/addon-manifest.schema.json)
- [extension-sdk/contract_check.py](../../extension-sdk/contract_check.py)
- [extension-sdk/hook-payload.schema.json](../../extension-sdk/hook-payload.schema.json)
- [extension-sdk/sample_connector.py](../../extension-sdk/sample_connector.py)
- [extension-sdk/webhook-event.schema.json](../../extension-sdk/webhook-event.schema.json)
- [internal/pdftext/pdf_fonts.go](../../internal/pdftext/pdf_fonts.go)
- [internal/pdftext/pdf_read.go](../../internal/pdftext/pdf_read.go)
- [internal/pdftext/pdf_writer.go](../../internal/pdftext/pdf_writer.go)
- [internal/server/handlers_addons.go](../../internal/server/handlers_addons.go)
- [internal/server/handlers_ai_access.go](../../internal/server/handlers_ai_access.go)
- [internal/server/handlers_api_access.go](../../internal/server/handlers_api_access.go)
- [internal/server/handlers_api_access_docs.go](../../internal/server/handlers_api_access_docs.go)
- [internal/server/handlers_api_access_pdf.go](../../internal/server/handlers_api_access_pdf.go)
- [internal/server/handlers_doc_events.go](../../internal/server/handlers_doc_events.go)
- [internal/server/handlers_oauth_token.go](../../internal/server/handlers_oauth_token.go)
- [internal/server/handlers_public_actions.go](../../internal/server/handlers_public_actions.go)
- [internal/server/handlers_public_api_admin.go](../../internal/server/handlers_public_api_admin.go)
- [internal/server/handlers_public_api_v1.go](../../internal/server/handlers_public_api_v1.go)
- [internal/server/handlers_public_records.go](../../internal/server/handlers_public_records.go)
- [internal/server/handlers_public_reports.go](../../internal/server/handlers_public_reports.go)
- [internal/server/middleware_public_api.go](../../internal/server/middleware_public_api.go)
- [internal/server/openapi_public_v1.go](../../internal/server/openapi_public_v1.go)
- [internal/server/openapi_public_v31.go](../../internal/server/openapi_public_v31.go)
- [internal/server/routes_public_api_v1.go](../../internal/server/routes_public_api_v1.go)
- [public/addon-notes-panel.js](../../public/addon-notes-panel.js)
- [public/api-access.css](../../public/api-access.css)
- [public/api-claim.html](../../public/api-claim.html)
- [public/api-claim.js](../../public/api-claim.js)
- [public/api-docs-viewer.js](../../public/api-docs-viewer.js)
- [public/api-docs.html](../../public/api-docs.html)
- [public/api-docs.js](../../public/api-docs.js)
- [public/api-key-once.js](../../public/api-key-once.js)

</details>

### Autonomic — Background & Reflexes

*Runs without anyone asking it to: outbox drain, pollers, alerting, scheduled sweeps.*

#### Event Outbox & Async Job Runner

The reason a slow third party can never hang a checkout: business writes publish an event into integration_event_outbox inside the same DB transaction, and a background poller drains it afterwards. Retry and integration logs live here too. Stage 38.6 adds a general-purpose async job runner (SELECT...FOR UPDATE SKIP LOCKED claiming, lease/heartbeat, retry/backoff, DeadLettered DLQ, a visibility screen) that any future job type registers a handler with; Stage 38.4's HMAC-signed webhook subscriptions are its first real consumer, fanning out from a committed outbox event to one webhook_delivery job per matching subscription.

**Most connected symbols**

- `Parse()` — [internal/formula/formula.go](../../internal/formula/formula.go#L181) · degree 368
- `IsSchedulerLeader()` — [engines/scheduler_leader.go](../../engines/scheduler_leader.go#L53) · degree 64
- `sweepTenantSchemas()` — [engines/worker_sweep.go](../../engines/worker_sweep.go#L69) · degree 55
- `scan()` — [internal/formula/formula.go](../../internal/formula/formula.go#L259) · degree 54
- `Value` — [internal/formula/formula.go](../../internal/formula/formula.go#L52) · degree 48
- `TaskProgress()` — [engines/task_runs.go](../../engines/task_runs.go#L91) · degree 42

**Wired to**

- → **Product Information (PIM)** — 58 relationships, 45 inferred
- → **Tenancy, Packaging & Settings** — 33 relationships, 31 inferred
- → **Logging, Alerting & Notifications** — 29 relationships, 29 inferred
- → **Persistence & Migrations** — 23 relationships, 23 inferred
- → **Extension Platform** — 22 relationships, 22 inferred
- → **Device Printing (PrintBridge)** — 17 relationships, 17 inferred
- → **Error & Message Catalog** — 14 relationships, 14 inferred
- → **Document Kernel** — 14 relationships, 14 inferred
- ← **Product Information (PIM)** — 115 relationships, 100 inferred
- ← **Channel Connectors** — 58 relationships, 54 inferred
- ← **Finance & General Ledger** — 58 relationships, 58 inferred
- ← **Fixed Assets, Service & Quality Management** — 49 relationships, 48 inferred
- ← **Reporting Engine** — 46 relationships, 44 inferred
- ← **Procurement & Vendors** — 39 relationships, 39 inferred
- ← **Logging, Alerting & Notifications** — 33 relationships, 29 inferred
- ← **Orders & Fulfillment (OMS)** — 31 relationships, 29 inferred

<details><summary>23 files</summary>

- [engines/bulk_outcome.go](../../engines/bulk_outcome.go)
- [engines/change_watch.go](../../engines/change_watch.go)
- [engines/environment.go](../../engines/environment.go)
- [engines/integration_log_retention.go](../../engines/integration_log_retention.go)
- [engines/jobrunner.go](../../engines/jobrunner.go)
- [engines/jobs_my_tasks.go](../../engines/jobs_my_tasks.go)
- [engines/mail_send.go](../../engines/mail_send.go)
- [engines/outbox.go](../../engines/outbox.go)
- [engines/outbox_email.go](../../engines/outbox_email.go)
- [engines/outside_calls.go](../../engines/outside_calls.go)
- [engines/scheduler_leader.go](../../engines/scheduler_leader.go)
- [engines/task_runs.go](../../engines/task_runs.go)
- [engines/webhook.go](../../engines/webhook.go)
- [engines/worker_sweep.go](../../engines/worker_sweep.go)
- [engines/workflow.go](../../engines/workflow.go)
- [engines/workflow_run.go](../../engines/workflow_run.go)
- [engines/workflow_send.go](../../engines/workflow_send.go)
- [internal/formula/formula.go](../../internal/formula/formula.go)
- [internal/formula/run.go](../../internal/formula/run.go)
- [internal/server/handlers_environment.go](../../internal/server/handlers_environment.go)
- [internal/server/handlers_jobrunner.go](../../internal/server/handlers_jobrunner.go)
- [internal/server/handlers_workflows.go](../../internal/server/handlers_workflows.go)
- [internal/sftp/sftp.go](../../internal/sftp/sftp.go)

</details>

#### Logging, Alerting & Notifications

Audit log, system error log (a PANIC alerts immediately), the ops alert monitor that watches error rates and async-job queue depth per tenant schema, the request-to-outbox-to-job correlation id, the liveness and readiness probes, user/ops notifications, the ops status surface, and the concurrency scale simulator.

**Most connected symbols**

- `LogAuditEvent()` — [engines/logs.go](../../engines/logs.go#L65) · degree 617
- `LogSystemError()` — [engines/logs.go](../../engines/logs.go#L290) · degree 187
- `LogAuditEventCtx()` — [engines/logs.go](../../engines/logs.go#L74) · degree 62
- `CutText()` — [engines/text_cut.go](../../engines/text_cut.go#L21) · degree 44
- `SetAuditActorTx()` — [engines/audit_actor.go](../../engines/audit_actor.go#L23) · degree 39
- `DispatchNotification()` — [engines/notifications.go](../../engines/notifications.go#L78) · degree 38

**Wired to**

- → **Error & Message Catalog** — 55 relationships, 55 inferred
- → **Event Outbox & Async Job Runner** — 33 relationships, 29 inferred
- → **Persistence & Migrations** — 25 relationships, 25 inferred
- → **Reporting Engine** — 22 relationships, 20 inferred
- → **Document Kernel** — 15 relationships, 15 inferred
- → **Shipping & Logistics** — 15 relationships, 15 inferred
- → **Tenancy, Packaging & Settings** — 14 relationships, 13 inferred
- → **Finance & General Ledger** — 12 relationships, 12 inferred
- ← **Finance & General Ledger** — 100 relationships, 100 inferred
- ← **Warehouse Management (WMS)** — 90 relationships, 90 inferred
- ← **Procurement & Vendors** — 78 relationships, 78 inferred
- ← **Product Information (PIM)** — 70 relationships, 70 inferred
- ← **Identity, RBAC & MFA** — 67 relationships, 67 inferred
- ← **Inventory & Planning** — 67 relationships, 67 inferred
- ← **Orders & Fulfillment (OMS)** — 63 relationships, 63 inferred
- ← **Security Baseline & Attack Surface** — 60 relationships, 59 inferred

<details><summary>22 files</summary>

- [engines/advice_score.go](../../engines/advice_score.go)
- [engines/alerting.go](../../engines/alerting.go)
- [engines/audit_actor.go](../../engines/audit_actor.go)
- [engines/audit_archive.go](../../engines/audit_archive.go)
- [engines/audit_evidence.go](../../engines/audit_evidence.go)
- [engines/audit_trail_report.go](../../engines/audit_trail_report.go)
- [engines/correlation.go](../../engines/correlation.go)
- [engines/document_edit_audit.go](../../engines/document_edit_audit.go)
- [engines/logs.go](../../engines/logs.go)
- [engines/notifications.go](../../engines/notifications.go)
- [engines/ops_health_findings.go](../../engines/ops_health_findings.go)
- [engines/platform_server_load.go](../../engines/platform_server_load.go)
- [engines/platform_storage.go](../../engines/platform_storage.go)
- [engines/platform_system_faults.go](../../engines/platform_system_faults.go)
- [engines/repeated_corrections.go](../../engines/repeated_corrections.go)
- [engines/report_where_work_waits.go](../../engines/report_where_work_waits.go)
- [engines/scale.go](../../engines/scale.go)
- [engines/text_cut.go](../../engines/text_cut.go)
- [internal/server/handlers_browser_errors.go](../../internal/server/handlers_browser_errors.go)
- [internal/server/handlers_operations.go](../../internal/server/handlers_operations.go)
- [internal/server/handlers_ops_status.go](../../internal/server/handlers_ops_status.go)
- [internal/server/handlers_readiness.go](../../internal/server/handlers_readiness.go)

</details>

### Hippocampus — Written Memory

*What this project knows about itself: the backlog, the ledger, the guides, the handover note.*

#### Project Documentation

The big 3 (micro_checklist / project_ledger / ai_handover) plus the guides, SOPs, in-app help, architecture notes, runbooks and the archive of dated and superseded material. docs/README.md is the front door. This is where the project stores what it knows about itself between sessions.

**Most connected symbols**

- `Index` — [internal/kb/build.go](../../internal/kb/build.go#L88) · degree 67
- `Build()` — [internal/kb/build.go](../../internal/kb/build.go#L297) · degree 36
- `inspect()` — [cmd/doclint/main.go](../../cmd/doclint/main.go#L175) · degree 27
- `DriftGuards()` — [internal/kb/drift.go](../../internal/kb/drift.go#L90) · degree 23
- `RenderMarkdown()` — [internal/kb/markdown.go](../../internal/kb/markdown.go#L27) · degree 22
- `validateCapabilities()` — [cmd/doclint/capabilities.go](../../cmd/doclint/capabilities.go#L235) · degree 16

**Wired to**

- → **Event Outbox & Async Job Runner** — 11 relationships, 11 inferred
- → **Security Baseline & Attack Surface** — 10 relationships, 4 inferred
- → **Build, Deploy & Operate** — 8 relationships, 1 inferred
- → **Error & Message Catalog** — 4 relationships, 4 inferred
- → **The Brain Map (this)** — 3 relationships, all extracted
- → **Extension Platform** — 3 relationships, all extracted
- → **HTTP Edge & Middleware** — 2 relationships, 2 inferred
- → **Reporting Engine** — 2 relationships, 2 inferred
- ← **The Brain Map (this)** — 350 relationships, 1 inferred
- ← **Build, Deploy & Operate** — 15 relationships, 11 inferred
- ← **Inventory & Planning** — 6 relationships, 6 inferred
- ← **Bulk Data I/O** — 4 relationships, 4 inferred
- ← **Error & Message Catalog** — 3 relationships, 3 inferred
- ← **Procurement & Vendors** — 3 relationships, 3 inferred
- ← **Tenancy, Packaging & Settings** — 3 relationships, 3 inferred
- ← **Extension Platform** — 2 relationships, 2 inferred

<details><summary>602 files</summary>

- [AGENTS.md](../../AGENTS.md)
- [CONTRIBUTING.md](../../CONTRIBUTING.md)
- [README.md](../../README.md)
- [cmd/doclint/capabilities.go](../../cmd/doclint/capabilities.go)
- [cmd/doclint/external.go](../../cmd/doclint/external.go)
- [cmd/doclint/main.go](../../cmd/doclint/main.go)
- [cmd/genkb/main.go](../../cmd/genkb/main.go)
- [docs/README.md](../../docs/README.md)
- [docs/ai_handover.md](../../docs/ai_handover.md)
- [docs/api/compatibility-policy.md](../../docs/api/compatibility-policy.md)
- [docs/api/generated/public-v1.json](../../docs/api/generated/public-v1.json)
- [docs/api/message-catalog.md](../../docs/api/message-catalog.md)
- [docs/api/overview.md](../../docs/api/overview.md)
- [docs/api/public-api-v1.md](../../docs/api/public-api-v1.md)
- [docs/architecture/current-architecture.md](../../docs/architecture/current-architecture.md)
- [docs/architecture/data-and-runtime-views.md](../../docs/architecture/data-and-runtime-views.md)
- [docs/architecture/decisions/2026-09-07-existing-topology.md](../../docs/architecture/decisions/2026-09-07-existing-topology.md)
- [docs/architecture/decisions/adr-template.md](../../docs/architecture/decisions/adr-template.md)
- [docs/architecture/decisions/decision-register.md](../../docs/architecture/decisions/decision-register.md)
- [docs/architecture/industry-profiles.md](../../docs/architecture/industry-profiles.md)
- [docs/architecture/pos-proposed-design.md](../../docs/architecture/pos-proposed-design.md)
- [docs/archive/audits/documentation-architecture-plan-2026-09-01.md](../../docs/archive/audits/documentation-architecture-plan-2026-09-01.md)
- [docs/archive/audits/durability-audit-2026-07-31.md](../../docs/archive/audits/durability-audit-2026-07-31.md)
- [docs/archive/audits/erp-audit-2026-09-16-summary.json](../../docs/archive/audits/erp-audit-2026-09-16-summary.json)
- [docs/archive/audits/erp-deep-persona-audit-2026-09-01.md](../../docs/archive/audits/erp-deep-persona-audit-2026-09-01.md)
- [docs/archive/audits/erp-functional-audit-2026-10-05.md](../../docs/archive/audits/erp-functional-audit-2026-10-05.md)
- [docs/archive/audits/erp-independent-audit-2026-09-16.md](../../docs/archive/audits/erp-independent-audit-2026-09-16.md)
- [docs/archive/audits/erp-loopholes-analysis.md](../../docs/archive/audits/erp-loopholes-analysis.md)
- [docs/archive/audits/erp-usability-observations-2026-10-04.json](../../docs/archive/audits/erp-usability-observations-2026-10-04.json)
- [docs/archive/audits/erp-usability-screen-register-2026-10-04.md](../../docs/archive/audits/erp-usability-screen-register-2026-10-04.md)
- [docs/archive/audits/lightweight-smoothness-plan-2026-09-01.md](../../docs/archive/audits/lightweight-smoothness-plan-2026-09-01.md)
- [docs/archive/audits/qc-exhaustive-report.md](../../docs/archive/audits/qc-exhaustive-report.md)
- [docs/archive/audits/release-budget-evidence-2026-10-04.md](../../docs/archive/audits/release-budget-evidence-2026-10-04.md)
- [docs/archive/audits/release-budget-report-2026-10-04.json](../../docs/archive/audits/release-budget-report-2026-10-04.json)
- [docs/archive/audits/stage47-endpoint-mutation-map-2026-09-03.md](../../docs/archive/audits/stage47-endpoint-mutation-map-2026-09-03.md)
- [docs/archive/audits/stage48-baseline-2026-09-09.json](../../docs/archive/audits/stage48-baseline-2026-09-09.json)
- [docs/archive/audits/stage48-capture-2026-09-09.json](../../docs/archive/audits/stage48-capture-2026-09-09.json)
- [docs/archive/audits/stage48-external-links-2026-09-09.json](../../docs/archive/audits/stage48-external-links-2026-09-09.json)
- [docs/archive/audits/stage48-verification-2026-09-09.md](../../docs/archive/audits/stage48-verification-2026-09-09.md)
- [docs/archive/audits/stage48-verification-2026-09-10.md](../../docs/archive/audits/stage48-verification-2026-09-10.md)
- [docs/archive/audits/stage55-shared-correctness-2026-10-04.json](../../docs/archive/audits/stage55-shared-correctness-2026-10-04.json)
- [docs/archive/audits/ux-manual-audit.md](../../docs/archive/audits/ux-manual-audit.md)
- [docs/archive/handovers/ai-handover-2026-09-09.md](../../docs/archive/handovers/ai-handover-2026-09-09.md)
- [docs/archive/handovers/ai-handover-2026-10-03.txt](../../docs/archive/handovers/ai-handover-2026-10-03.txt)
- [docs/archive/handovers/ai-handover-2026-10-26.md](../../docs/archive/handovers/ai-handover-2026-10-26.md)
- [docs/archive/legacy/architecture-evaluation.md](../../docs/archive/legacy/architecture-evaluation.md)
- [docs/archive/legacy/brd.md](../../docs/archive/legacy/brd.md)
- [docs/archive/legacy/erp-blueprint.md](../../docs/archive/legacy/erp-blueprint.md)
- [docs/archive/legacy/erp-maturity-master-plan.md](../../docs/archive/legacy/erp-maturity-master-plan.md)
- [docs/archive/legacy/framework-architecture.md](../../docs/archive/legacy/framework-architecture.md)
- [docs/archive/legacy/hardening-roadmap.md](../../docs/archive/legacy/hardening-roadmap.md)
- [docs/archive/legacy/implementation-plan.md](../../docs/archive/legacy/implementation-plan.md)
- [docs/archive/legacy/migration-and-retention-register.md](../../docs/archive/legacy/migration-and-retention-register.md)
- [docs/archive/legacy/modules-overview.md](../../docs/archive/legacy/modules-overview.md)
- [docs/archive/legacy/parity-master-plan.md](../../docs/archive/legacy/parity-master-plan.md)
- [docs/archive/legacy/pdf-blueprint-gap-analysis.md](../../docs/archive/legacy/pdf-blueprint-gap-analysis.md)
- [docs/archive/legacy/permission-matrix.md](../../docs/archive/legacy/permission-matrix.md)
- [docs/archive/legacy/pos-architecture.md](../../docs/archive/legacy/pos-architecture.md)
- [docs/archive/legacy/prd.md](../../docs/archive/legacy/prd.md)
- [docs/archive/legacy/screenshots-2026-08-01/approvals.png](../../docs/archive/legacy/screenshots-2026-08-01/approvals.png)
- [docs/archive/legacy/screenshots-2026-08-01/record-list.png](../../docs/archive/legacy/screenshots-2026-08-01/record-list.png)
- [docs/archive/legacy/screenshots-2026-08-01/screenshot-manifest.md](../../docs/archive/legacy/screenshots-2026-08-01/screenshot-manifest.md)
- [docs/archive/legacy/screenshots-2026-08-01/trial-balance.png](../../docs/archive/legacy/screenshots-2026-08-01/trial-balance.png)
- [docs/archive/legacy/wms-parity-plan.md](../../docs/archive/legacy/wms-parity-plan.md)
- [docs/archive/micro_checklist_closed_stages.md](../../docs/archive/micro_checklist_closed_stages.md)
- [docs/archive/plans/api-access-all-modules-plan-2026-11-15.md](../../docs/archive/plans/api-access-all-modules-plan-2026-11-15.md)
- [docs/archive/plans/bulk-purchase-upload-plan-2026-10-22.md](../../docs/archive/plans/bulk-purchase-upload-plan-2026-10-22.md)
- [docs/archive/plans/d365-fo-playlist-gap-plan-2026-10-31.md](../../docs/archive/plans/d365-fo-playlist-gap-plan-2026-10-31.md)
- [docs/archive/plans/grn-receive-verify-mrp-plan-2026-10-18.md](../../docs/archive/plans/grn-receive-verify-mrp-plan-2026-10-18.md)
- [docs/archive/plans/navigation-simplification-plan-2026-10-18.md](../../docs/archive/plans/navigation-simplification-plan-2026-10-18.md)
- [docs/archive/plans/oms-hopping-engine-plan-2026-11-28.md](../../docs/archive/plans/oms-hopping-engine-plan-2026-11-28.md)
- [docs/archive/plans/pos-b2b-offers-online-bills-plan-2026-11-15.md](../../docs/archive/plans/pos-b2b-offers-online-bills-plan-2026-11-15.md)
- [docs/archive/plans/pos-store-billing-plan-2026-10-18.md](../../docs/archive/plans/pos-store-billing-plan-2026-10-18.md)
- [docs/archive/plans/setup-workbook-plan-2026-10-21.md](../../docs/archive/plans/setup-workbook-plan-2026-10-21.md)
- [docs/archive/plans/shortcuts-plan-2026-10-26.md](../../docs/archive/plans/shortcuts-plan-2026-10-26.md)
- [docs/archive/plans/smarter-erp-plan-2026-12-09.md](../../docs/archive/plans/smarter-erp-plan-2026-12-09.md)
- [docs/archive/plans/submenus-not-tab-strips-plan-2026-11-03.md](../../docs/archive/plans/submenus-not-tab-strips-plan-2026-11-03.md)
- [docs/archive/project_ledger_sections_4_62.md](../../docs/archive/project_ledger_sections_4_62.md)
- [docs/archive/readme.md](../../docs/archive/readme.md)
- [docs/archive/renamed-files-2026-11-11.md](../../docs/archive/renamed-files-2026-11-11.md)
- [docs/data/business-definitions.json](../../docs/data/business-definitions.json)
- [docs/data/data-handbook.md](../../docs/data/data-handbook.md)
- [docs/data/generated/dictionary.json](../../docs/data/generated/dictionary.json)
- [docs/data/generated/dictionary.md](../../docs/data/generated/dictionary.md)
- [docs/data/registry-snapshot.json](../../docs/data/registry-snapshot.json)
- [docs/engineering/developer-setup.md](../../docs/engineering/developer-setup.md)
- [docs/engineering/extension-hooks-checklist.md](../../docs/engineering/extension-hooks-checklist.md)
- [docs/engineering/github-security-checklist.md](../../docs/engineering/github-security-checklist.md)
- [docs/engineering/repository-restructure-2026-11-10.md](../../docs/engineering/repository-restructure-2026-11-10.md)
- [docs/generated/brain-manifest.json](../../docs/generated/brain-manifest.json)
- [docs/generated/capability-catalog.md](../../docs/generated/capability-catalog.md)
- [docs/generated/governance-manifest.json](../../docs/generated/governance-manifest.json)
- [docs/generated/guides-manifest.json](../../docs/generated/guides-manifest.json)
- [docs/generated/kb-manifest.json](../../docs/generated/kb-manifest.json)
- [docs/generated/manuals-manifest.json](../../docs/generated/manuals-manifest.json)
- [docs/generated/requirements-traceability.md](../../docs/generated/requirements-traceability.md)
- [docs/governance/authority-matrix.md](../../docs/governance/authority-matrix.md)
- [docs/governance/document-register.json](../../docs/governance/document-register.json)
- [docs/governance/documentation-standard.md](../../docs/governance/documentation-standard.md)
- [docs/governance/generation.json](../../docs/governance/generation.json)
- [docs/governance/health-and-walkthroughs.md](../../docs/governance/health-and-walkthroughs.md)
- [docs/governance/manual-selection.json](../../docs/governance/manual-selection.json)
- [docs/governance/register-policy.json](../../docs/governance/register-policy.json)
- [docs/governance/release-acceptance.md](../../docs/governance/release-acceptance.md)
- [docs/governance/screenshot-capture.md](../../docs/governance/screenshot-capture.md)
- [docs/guides/admin-guide-control-panel-and-data-console.md](../../docs/guides/admin-guide-control-panel-and-data-console.md)
- [docs/guides/admin-guide-developer-and-glossary.md](../../docs/guides/admin-guide-developer-and-glossary.md)
- [docs/guides/admin-guide-finance-automation-and-close.md](../../docs/guides/admin-guide-finance-automation-and-close.md)
- [docs/guides/admin-guide-finance-integrations-and-go-live.md](../../docs/guides/admin-guide-finance-integrations-and-go-live.md)
- [docs/guides/admin-guide-foundation-users-and-settings.md](../../docs/guides/admin-guide-foundation-users-and-settings.md)
- [docs/guides/admin-guide-items-printing-and-stock.md](../../docs/guides/admin-guide-items-printing-and-stock.md)
- [docs/guides/admin-guide-meta-ads.md](../../docs/guides/admin-guide-meta-ads.md)
- [docs/guides/admin-guide-purchasing-and-vendors.md](../../docs/guides/admin-guide-purchasing-and-vendors.md)
- [docs/guides/admin-guide-security-and-operations.md](../../docs/guides/admin-guide-security-and-operations.md)
- [docs/guides/admin-guide-settings-numbering-and-batches.md](../../docs/guides/admin-guide-settings-numbering-and-batches.md)
- [docs/guides/admin-guide-stickers-and-print-templates.md](../../docs/guides/admin-guide-stickers-and-print-templates.md)
- [docs/guides/admin-guide-tills-and-stock-locations.md](../../docs/guides/admin-guide-tills-and-stock-locations.md)
- [docs/guides/admin-guide-warehouse-and-orders.md](../../docs/guides/admin-guide-warehouse-and-orders.md)
- [docs/guides/admin-guide.md](../../docs/guides/admin-guide.md)
- [docs/guides/admin-sop.md](../../docs/guides/admin-sop.md)
- [docs/guides/capture-screenshots.js](../../docs/guides/capture-screenshots.js)
- [docs/guides/capture-screenshots.test.cjs](../../docs/guides/capture-screenshots.test.cjs)
- [docs/guides/error-codes.md](../../docs/guides/error-codes.md)
- [docs/guides/img/configuration.png](../../docs/guides/img/configuration.png)
- [docs/guides/img/goods-receipt.png](../../docs/guides/img/goods-receipt.png)
- [docs/guides/img/inventory.png](../../docs/guides/img/inventory.png)
- [docs/guides/img/json-line-editor.png](../../docs/guides/img/json-line-editor.png)
- [docs/guides/img/pos-billing.png](../../docs/guides/img/pos-billing.png)
- [docs/guides/img/purchase-order.png](../../docs/guides/img/purchase-order.png)
- [docs/guides/img/reports.png](../../docs/guides/img/reports.png)
- [docs/guides/img/roles.png](../../docs/guides/img/roles.png)
- [docs/guides/img/setup-menu.png](../../docs/guides/img/setup-menu.png)
- [docs/guides/img/sidebar.png](../../docs/guides/img/sidebar.png)
- [docs/guides/po-setup-guide.md](../../docs/guides/po-setup-guide.md)
- [docs/guides/report-catalog.md](../../docs/guides/report-catalog.md)
- [docs/guides/silent-printing-setup.md](../../docs/guides/silent-printing-setup.md)
- [docs/guides/uat-checklist.md](../../docs/guides/uat-checklist.md)
- [docs/guides/update-guides.ps1](../../docs/guides/update-guides.ps1)
- [docs/guides/user-guide-finance-crm-and-approvals.md](../../docs/guides/user-guide-finance-crm-and-approvals.md)
- [docs/guides/user-guide-getting-started.md](../../docs/guides/user-guide-getting-started.md)
- [docs/guides/user-guide-labels-and-printing.md](../../docs/guides/user-guide-labels-and-printing.md)
- [docs/guides/user-guide-manufacturing-and-supply-planning.md](../../docs/guides/user-guide-manufacturing-and-supply-planning.md)
- [docs/guides/user-guide-master-data.md](../../docs/guides/user-guide-master-data.md)
- [docs/guides/user-guide-purchase-orders.md](../../docs/guides/user-guide-purchase-orders.md)
- [docs/guides/user-guide-receiving-and-transfers.md](../../docs/guides/user-guide-receiving-and-transfers.md)
- [docs/guides/user-guide-reports-and-orders.md](../../docs/guides/user-guide-reports-and-orders.md)
- [docs/guides/user-guide-selling-and-stock.md](../../docs/guides/user-guide-selling-and-stock.md)
- [docs/guides/user-guide-store-app-and-help.md](../../docs/guides/user-guide-store-app-and-help.md)
- [docs/guides/user-guide.md](../../docs/guides/user-guide.md)
- [docs/guides/user-sop.md](../../docs/guides/user-sop.md)
- [docs/kb/admin-operations/add-ons.md](../../docs/kb/admin-operations/add-ons.md)
- [docs/kb/admin-operations/audit-trail.md](../../docs/kb/admin-operations/audit-trail.md)
- [docs/kb/admin-operations/backup-and-restore.md](../../docs/kb/admin-operations/backup-and-restore.md)
- [docs/kb/admin-operations/data-healer.md](../../docs/kb/admin-operations/data-healer.md)
- [docs/kb/admin-operations/incident-response.md](../../docs/kb/admin-operations/incident-response.md)
- [docs/kb/admin-operations/subscription.md](../../docs/kb/admin-operations/subscription.md)
- [docs/kb/admin-operations/workflows.md](../../docs/kb/admin-operations/workflows.md)
- [docs/kb/easy-guide/easy-buying.md](../../docs/kb/easy-guide/easy-buying.md)
- [docs/kb/easy-guide/easy-customers.md](../../docs/kb/easy-guide/easy-customers.md)
- [docs/kb/easy-guide/easy-making.md](../../docs/kb/easy-guide/easy-making.md)
- [docs/kb/easy-guide/easy-money.md](../../docs/kb/easy-guide/easy-money.md)
- [docs/kb/easy-guide/easy-online-orders.md](../../docs/kb/easy-guide/easy-online-orders.md)
- [docs/kb/easy-guide/easy-people.md](../../docs/kb/easy-guide/easy-people.md)
- [docs/kb/easy-guide/easy-printing.md](../../docs/kb/easy-guide/easy-printing.md)
- [docs/kb/easy-guide/easy-problems.md](../../docs/kb/easy-guide/easy-problems.md)
- [docs/kb/easy-guide/easy-products.md](../../docs/kb/easy-guide/easy-products.md)
- [docs/kb/easy-guide/easy-reports.md](../../docs/kb/easy-guide/easy-reports.md)
- [docs/kb/easy-guide/easy-screens.md](../../docs/kb/easy-guide/easy-screens.md)
- [docs/kb/easy-guide/easy-selling.md](../../docs/kb/easy-guide/easy-selling.md)
- [docs/kb/easy-guide/easy-settings.md](../../docs/kb/easy-guide/easy-settings.md)
- [docs/kb/easy-guide/easy-start.md](../../docs/kb/easy-guide/easy-start.md)
- [docs/kb/easy-guide/easy-stock.md](../../docs/kb/easy-guide/easy-stock.md)
- [docs/kb/easy-guide/easy-warehouse.md](../../docs/kb/easy-guide/easy-warehouse.md)
- [docs/kb/getting-started/finding-your-way-around.md](../../docs/kb/getting-started/finding-your-way-around.md)
- [docs/kb/getting-started/first-login.md](../../docs/kb/getting-started/first-login.md)
- [docs/kb/getting-started/first-order.md](../../docs/kb/getting-started/first-order.md)
- [docs/kb/getting-started/guide.md](../../docs/kb/getting-started/guide.md)
- [docs/kb/getting-started/how-a-sale-works.md](../../docs/kb/getting-started/how-a-sale-works.md)
- [docs/kb/getting-started/how-buying-works.md](../../docs/kb/getting-started/how-buying-works.md)
- [docs/kb/getting-started/keyboard-shortcuts.md](../../docs/kb/getting-started/keyboard-shortcuts.md)
- [docs/kb/getting-started/open-a-shop-and-make-your-first-sale.md](../../docs/kb/getting-started/open-a-shop-and-make-your-first-sale.md)
- [docs/kb/getting-started/progress.md](../../docs/kb/getting-started/progress.md)
- [docs/kb/getting-started/using-task-help.md](../../docs/kb/getting-started/using-task-help.md)
- [docs/kb/getting-started/what-is-this-system.md](../../docs/kb/getting-started/what-is-this-system.md)
- [docs/kb/img/contract-new.webp](../../docs/kb/img/contract-new.webp)
- [docs/kb/img/cycle-count.webp](../../docs/kb/img/cycle-count.webp)
- [docs/kb/img/expense-claim-new.webp](../../docs/kb/img/expense-claim-new.webp)
- [docs/kb/img/gate-entry-new.webp](../../docs/kb/img/gate-entry-new.webp)
- [docs/kb/img/grn-new.webp](../../docs/kb/img/grn-new.webp)
- [docs/kb/img/journal-voucher-new.webp](../../docs/kb/img/journal-voucher-new.webp)
- [docs/kb/img/loyalty.webp](../../docs/kb/img/loyalty.webp)
- [docs/kb/img/oms-order-new.webp](../../docs/kb/img/oms-order-new.webp)
- [docs/kb/img/po-composer.webp](../../docs/kb/img/po-composer.webp)
- [docs/kb/img/pos-sale.webp](../../docs/kb/img/pos-sale.webp)
- [docs/kb/img/prefix-config-new.webp](../../docs/kb/img/prefix-config-new.webp)
- [docs/kb/img/product-group-new.webp](../../docs/kb/img/product-group-new.webp)
- [docs/kb/img/production-order-new.webp](../../docs/kb/img/production-order-new.webp)
- [docs/kb/img/purchase-return-new.webp](../../docs/kb/img/purchase-return-new.webp)
- [docs/kb/img/requisition-new.webp](../../docs/kb/img/requisition-new.webp)
- [docs/kb/img/rfq-new.webp](../../docs/kb/img/rfq-new.webp)
- [docs/kb/img/service-entry-new.webp](../../docs/kb/img/service-entry-new.webp)
- [docs/kb/img/transfer-new.webp](../../docs/kb/img/transfer-new.webp)
- [docs/kb/img/vendor-invoice-new.webp](../../docs/kb/img/vendor-invoice-new.webp)
- [docs/kb/module-handbooks/appointment-calendar.md](../../docs/kb/module-handbooks/appointment-calendar.md)
- [docs/kb/module-handbooks/assets.md](../../docs/kb/module-handbooks/assets.md)
- [docs/kb/module-handbooks/channel-connectors.md](../../docs/kb/module-handbooks/channel-connectors.md)
- [docs/kb/module-handbooks/courier-integrations.md](../../docs/kb/module-handbooks/courier-integrations.md)
- [docs/kb/module-handbooks/crm-loyalty.md](../../docs/kb/module-handbooks/crm-loyalty.md)
- [docs/kb/module-handbooks/custom-dashboards.md](../../docs/kb/module-handbooks/custom-dashboards.md)
- [docs/kb/module-handbooks/expenses.md](../../docs/kb/module-handbooks/expenses.md)
- [docs/kb/module-handbooks/finance-tax.md](../../docs/kb/module-handbooks/finance-tax.md)
- [docs/kb/module-handbooks/hr-payroll.md](../../docs/kb/module-handbooks/hr-payroll.md)
- [docs/kb/module-handbooks/inventory-wms-operations.md](../../docs/kb/module-handbooks/inventory-wms-operations.md)
- [docs/kb/module-handbooks/loading-dock.md](../../docs/kb/module-handbooks/loading-dock.md)
- [docs/kb/module-handbooks/manufacturing-mrp.md](../../docs/kb/module-handbooks/manufacturing-mrp.md)
- [docs/kb/module-handbooks/network-planning.md](../../docs/kb/module-handbooks/network-planning.md)
- [docs/kb/module-handbooks/oms-order-management.md](../../docs/kb/module-handbooks/oms-order-management.md)
- [docs/kb/module-handbooks/pim-product-groups.md](../../docs/kb/module-handbooks/pim-product-groups.md)
- [docs/kb/module-handbooks/pim-pxm.md](../../docs/kb/module-handbooks/pim-pxm.md)
- [docs/kb/module-handbooks/place-hold.md](../../docs/kb/module-handbooks/place-hold.md)
- [docs/kb/module-handbooks/platform-control-panel.md](../../docs/kb/module-handbooks/platform-control-panel.md)
- [docs/kb/module-handbooks/pos-operations.md](../../docs/kb/module-handbooks/pos-operations.md)
- [docs/kb/module-handbooks/printing-stickers-and-documents.md](../../docs/kb/module-handbooks/printing-stickers-and-documents.md)
- [docs/kb/module-handbooks/privacy-approvals.md](../../docs/kb/module-handbooks/privacy-approvals.md)
- [docs/kb/module-handbooks/procurement.md](../../docs/kb/module-handbooks/procurement.md)
- [docs/kb/module-handbooks/purchase-contracts-and-service-entries.md](../../docs/kb/module-handbooks/purchase-contracts-and-service-entries.md)
- [docs/kb/module-handbooks/returns-and-refunds.md](../../docs/kb/module-handbooks/returns-and-refunds.md)
- [docs/kb/module-handbooks/rf-lot-and-serial.md](../../docs/kb/module-handbooks/rf-lot-and-serial.md)
- [docs/kb/module-handbooks/security-approvals.md](../../docs/kb/module-handbooks/security-approvals.md)
- [docs/kb/module-handbooks/settings-and-configuration.md](../../docs/kb/module-handbooks/settings-and-configuration.md)
- [docs/kb/module-handbooks/shopify.md](../../docs/kb/module-handbooks/shopify.md)
- [docs/kb/module-handbooks/sortation.md](../../docs/kb/module-handbooks/sortation.md)
- [docs/kb/module-handbooks/supplier-portal.md](../../docs/kb/module-handbooks/supplier-portal.md)
- [docs/kb/module-handbooks/traceability-batch-serial.md](../../docs/kb/module-handbooks/traceability-batch-serial.md)
- [docs/kb/module-handbooks/wms-start-here.md](../../docs/kb/module-handbooks/wms-start-here.md)
- [docs/kb/module-handbooks/yard-board.md](../../docs/kb/module-handbooks/yard-board.md)
- [docs/kb/reference/abbreviations.md](../../docs/kb/reference/abbreviations.md)
- [docs/kb/reference/country-phone-rules.md](../../docs/kb/reference/country-phone-rules.md)
- [docs/kb/reference/faq.md](../../docs/kb/reference/faq.md)
- [docs/kb/reference/glossary.md](../../docs/kb/reference/glossary.md)
- [docs/kb/reference/public-api-actions-reports-webhooks.md](../../docs/kb/reference/public-api-actions-reports-webhooks.md)
- [docs/kb/reference/public-api-authentication.md](../../docs/kb/reference/public-api-authentication.md)
- [docs/kb/reference/public-api-idempotency.md](../../docs/kb/reference/public-api-idempotency.md)
- [docs/kb/reference/public-api-records.md](../../docs/kb/reference/public-api-records.md)
- [docs/kb/reference/release-notes.md](../../docs/kb/reference/release-notes.md)
- [docs/kb/reference/report-catalog-2.md](../../docs/kb/reference/report-catalog-2.md)
- [docs/kb/reference/report-catalog-3.md](../../docs/kb/reference/report-catalog-3.md)
- [docs/kb/reference/report-catalog-4.md](../../docs/kb/reference/report-catalog-4.md)
- [docs/kb/reference/report-catalog-5.md](../../docs/kb/reference/report-catalog-5.md)
- [docs/kb/reference/report-catalog-6.md](../../docs/kb/reference/report-catalog-6.md)
- [docs/kb/reference/report-catalog.md](../../docs/kb/reference/report-catalog.md)
- [docs/kb/role-journeys/journey-admin.md](../../docs/kb/role-journeys/journey-admin.md)
- [docs/kb/role-journeys/journey-cashier.md](../../docs/kb/role-journeys/journey-cashier.md)
- [docs/kb/role-journeys/journey-category-manager.md](../../docs/kb/role-journeys/journey-category-manager.md)
- [docs/kb/role-journeys/journey-finance.md](../../docs/kb/role-journeys/journey-finance.md)
- [docs/kb/role-journeys/journey-store-manager.md](../../docs/kb/role-journeys/journey-store-manager.md)
- [docs/kb/role-journeys/journey-warehouse-operator.md](../../docs/kb/role-journeys/journey-warehouse-operator.md)
- [docs/kb/role-journeys/role-journeys-overview.md](../../docs/kb/role-journeys/role-journeys-overview.md)
- [docs/kb/troubleshooting/error-code-reference-2.md](../../docs/kb/troubleshooting/error-code-reference-2.md)
- [docs/kb/troubleshooting/error-code-reference-3.md](../../docs/kb/troubleshooting/error-code-reference-3.md)
- [docs/kb/troubleshooting/error-code-reference-4.md](../../docs/kb/troubleshooting/error-code-reference-4.md)
- [docs/kb/troubleshooting/error-code-reference-5.md](../../docs/kb/troubleshooting/error-code-reference-5.md)
- [docs/kb/troubleshooting/error-code-reference.md](../../docs/kb/troubleshooting/error-code-reference.md)
- [docs/kb/troubleshooting/error-codes.md](../../docs/kb/troubleshooting/error-codes.md)
- [docs/kb/troubleshooting/troubleshooting-index.md](../../docs/kb/troubleshooting/troubleshooting-index.md)
- [docs/kb/troubleshooting/unlock-in-seconds.md](../../docs/kb/troubleshooting/unlock-in-seconds.md)
- [docs/kb/update-kb.ps1](../../docs/kb/update-kb.ps1)
- [docs/legal/document-register.md](../../docs/legal/document-register.md)
- [docs/legal/privacy-applicability.md](../../docs/legal/privacy-applicability.md)
- [docs/legal/templates/developer-agreement.md](../../docs/legal/templates/developer-agreement.md)
- [docs/manuals/manuals.md](../../docs/manuals/manuals.md)
- [docs/manuals/tenant-admin-manual.html](../../docs/manuals/tenant-admin-manual.html)
- [docs/manuals/user-manual.html](../../docs/manuals/user-manual.html)
- [docs/micro_checklist.md](../../docs/micro_checklist.md)
- [docs/onboarding/delivery-workbook.md](../../docs/onboarding/delivery-workbook.md)
- [docs/onboarding/onboarding-workbook.md](../../docs/onboarding/onboarding-workbook.md)
- [docs/onboarding/operating-procedure-template.md](../../docs/onboarding/operating-procedure-template.md)
- [docs/operations/backup-restore.md](../../docs/operations/backup-restore.md)
- [docs/operations/browser-performance-budgets.md](../../docs/operations/browser-performance-budgets.md)
- [docs/operations/ca-confirmation-pack.md](../../docs/operations/ca-confirmation-pack.md)
- [docs/operations/connector-live-verification.md](../../docs/operations/connector-live-verification.md)
- [docs/operations/crm-journeys-setup.md](../../docs/operations/crm-journeys-setup.md)
- [docs/operations/go-live-decisions.md](../../docs/operations/go-live-decisions.md)
- [docs/operations/hypercare-plan.md](../../docs/operations/hypercare-plan.md)
- [docs/operations/incident-runbook.md](../../docs/operations/incident-runbook.md)
- [docs/operations/install-and-sandbox.md](../../docs/operations/install-and-sandbox.md)
- [docs/operations/journeylab.md](../../docs/operations/journeylab.md)
- [docs/operations/owner-checklist.md](../../docs/operations/owner-checklist.md)
- [docs/operations/pentest-scope.md](../../docs/operations/pentest-scope.md)
- [docs/operations/railway-staging.md](../../docs/operations/railway-staging.md)
- [docs/operations/release-candidate-gate.md](../../docs/operations/release-candidate-gate.md)
- [docs/operations/restore-drill-log.md](../../docs/operations/restore-drill-log.md)
- [docs/operations/service-operations.md](../../docs/operations/service-operations.md)
- [docs/operations/storage-forecast.md](../../docs/operations/storage-forecast.md)
- [docs/operations/uat-run-sheet.md](../../docs/operations/uat-run-sheet.md)
- [docs/product/bld-002-test-configuration-inventory.md](../../docs/product/bld-002-test-configuration-inventory.md)
- [docs/product/capability-maturity.md](../../docs/product/capability-maturity.md)
- [docs/product/capability-register.json](../../docs/product/capability-register.json)
- [docs/product/crm-platform-plan-2026-10-19.md](../../docs/product/crm-platform-plan-2026-10-19.md)
- [docs/product/einvoice-iris-irp-plan-2026-10-17.md](../../docs/product/einvoice-iris-irp-plan-2026-10-17.md)
- [docs/product/erp-build-checklist.md](../../docs/product/erp-build-checklist.md)
- [docs/product/erp-functional-verification-plan-2026-10-04.md](../../docs/product/erp-functional-verification-plan-2026-10-04.md)
- [docs/product/erp-maturity-roadmap-2026-09-16.md](../../docs/product/erp-maturity-roadmap-2026-09-16.md)
- [docs/product/erp-module-usability-plan-2026-10-04.md](../../docs/product/erp-module-usability-plan-2026-10-04.md)
- [docs/product/erp-user-qa-2026-10-04.md](../../docs/product/erp-user-qa-2026-10-04.md)
- [docs/product/hosting-media-reports-gst-plan-2026-10-17.md](../../docs/product/hosting-media-reports-gst-plan-2026-10-17.md)
- [docs/product/inventory-planning-plan-2026-11-28.md](../../docs/product/inventory-planning-plan-2026-11-28.md)
- [docs/product/maturity-review-2026-12-17.md](../../docs/product/maturity-review-2026-12-17.md)
- [docs/product/one-click-flows-brd-2026-12-16.md](../../docs/product/one-click-flows-brd-2026-12-16.md)
- [docs/product/one-click-flows-prd-2026-12-16.md](../../docs/product/one-click-flows-prd-2026-12-16.md)
- [docs/product/one-click-flows-review-2026-12-16.md](../../docs/product/one-click-flows-review-2026-12-16.md)
- [docs/product/package-entitlements.md](../../docs/product/package-entitlements.md)
- [docs/product/recordings-gap-plan-2026-10-31.md](../../docs/product/recordings-gap-plan-2026-10-31.md)
- [docs/product/releases/0.1.0-development.md](../../docs/product/releases/0.1.0-development.md)
- [docs/product/report-catalog-coverage.md](../../docs/product/report-catalog-coverage.md)
- [docs/product/research/market-intelligence.md](../../docs/product/research/market-intelligence.md)
- [docs/product/research/oms-benchmark.md](../../docs/product/research/oms-benchmark.md)
- [docs/product/research/recordings/loyalty-d365.md](../../docs/product/research/recordings/loyalty-d365.md)
- [docs/product/research/recordings/pim-unbxd-saastify.md](../../docs/product/research/recordings/pim-unbxd-saastify.md)
- [docs/product/research/recordings/unicommerce.md](../../docs/product/research/recordings/unicommerce.md)
- [docs/product/research/recordings/wms-d365.md](../../docs/product/research/recordings/wms-d365.md)
- [docs/product/research/recordings/wms-infor-pwc.md](../../docs/product/research/recordings/wms-infor-pwc.md)
- [docs/product/research/system-design-lessons.md](../../docs/product/research/system-design-lessons.md)
- [docs/product/research/wms-benchmark.md](../../docs/product/research/wms-benchmark.md)
- [docs/product/roadmap.md](../../docs/product/roadmap.md)
- [docs/product/sales-pitch/convert-deck.ps1](../../docs/product/sales-pitch/convert-deck.ps1)
- [docs/product/sales-pitch/convert-overview.ps1](../../docs/product/sales-pitch/convert-overview.ps1)
- [docs/product/sales-pitch/convert-sales-files.cmd](../../docs/product/sales-pitch/convert-sales-files.cmd)
- [docs/product/sales-pitch/product-overview.md](../../docs/product/sales-pitch/product-overview.md)
- [docs/product/sales-pitch/readme.md](../../docs/product/sales-pitch/readme.md)
- [docs/product/sales-pitch/sales-pitch-deck.md](../../docs/product/sales-pitch/sales-pitch-deck.md)
- [docs/product/scaling-and-recovery-plan-2026-11-28.md](../../docs/product/scaling-and-recovery-plan-2026-11-28.md)
- [docs/product/vision.md](../../docs/product/vision.md)
- [docs/product/wholeops-improvement-roadmap.md](../../docs/product/wholeops-improvement-roadmap.md)
- [docs/product/wholeops-outsider-plan-2026-10-23.md](../../docs/product/wholeops-outsider-plan-2026-10-23.md)
- [docs/project_ledger.md](../../docs/project_ledger.md)
- [docs/qa/audit-browser.cjs](../../docs/qa/audit-browser.cjs)
- [docs/qa/audit-ui-tasks.cjs](../../docs/qa/audit-ui-tasks.cjs)
- [docs/qa/audit_deploy_mock.py](../../docs/qa/audit_deploy_mock.py)
- [docs/qa/audit_http.py](../../docs/qa/audit_http.py)
- [docs/qa/audit_restore.py](../../docs/qa/audit_restore.py)
- [docs/qa/big-table-rows.cjs](../../docs/qa/big-table-rows.cjs)
- [docs/qa/bld041-lazy-view-audit.cjs](../../docs/qa/bld041-lazy-view-audit.cjs)
- [docs/qa/bld041-print-paths.cjs](../../docs/qa/bld041-print-paths.cjs)
- [docs/qa/bld045-interaction-perf.cjs](../../docs/qa/bld045-interaction-perf.cjs)
- [docs/qa/browser-memory-growth.cjs](../../docs/qa/browser-memory-growth.cjs)
- [docs/qa/browser-xss-action-boundary.cjs](../../docs/qa/browser-xss-action-boundary.cjs)
- [docs/qa/browser-xss-boundary.cjs](../../docs/qa/browser-xss-boundary.cjs)
- [docs/qa/column-visibility-audit-2026-11-26.md](../../docs/qa/column-visibility-audit-2026-11-26.md)
- [docs/qa/control-and-device-matrix.md](../../docs/qa/control-and-device-matrix.md)
- [docs/qa/epic-ledger-compare-2026-11-10.md](../../docs/qa/epic-ledger-compare-2026-11-10.md)
- [docs/qa/epic-ledger.json](../../docs/qa/epic-ledger.json)
- [docs/qa/erp-audit-reproduction.md](../../docs/qa/erp-audit-reproduction.md)
- [docs/qa/erp-maturity-checklist.md](../../docs/qa/erp-maturity-checklist.md)
- [docs/qa/generated/backlog-journey-map.md](../../docs/qa/generated/backlog-journey-map.md)
- [docs/qa/generated/page-inventory.md](../../docs/qa/generated/page-inventory.md)
- [docs/qa/generated/security-assurance-statement.md](../../docs/qa/generated/security-assurance-statement.md)
- [docs/qa/generated/security-scorecard.md](../../docs/qa/generated/security-scorecard.md)
- [docs/qa/guide-org-cycle-2026-10-27.md](../../docs/qa/guide-org-cycle-2026-10-27.md)
- [docs/qa/journeylab/journeys-20261110-174440.json](../../docs/qa/journeylab/journeys-20261110-174440.json)
- [docs/qa/journeylab/journeys-20261110-174440.md](../../docs/qa/journeylab/journeys-20261110-174440.md)
- [docs/qa/journeylab/journeys-inject-mismatch-red-20261110-174705.json](../../docs/qa/journeylab/journeys-inject-mismatch-red-20261110-174705.json)
- [docs/qa/journeylab/journeys-inject-mismatch-red-20261110-174705.md](../../docs/qa/journeylab/journeys-inject-mismatch-red-20261110-174705.md)
- [docs/qa/journeylab/load-20261128-042044.json](../../docs/qa/journeylab/load-20261128-042044.json)
- [docs/qa/journeylab/load-20261128-042044.md](../../docs/qa/journeylab/load-20261128-042044.md)
- [docs/qa/journeylab/load-20261128-200943.json](../../docs/qa/journeylab/load-20261128-200943.json)
- [docs/qa/journeylab/load-20261128-200943.md](../../docs/qa/journeylab/load-20261128-200943.md)
- [docs/qa/journeylab/load-20261128-210555.json](../../docs/qa/journeylab/load-20261128-210555.json)
- [docs/qa/journeylab/load-20261128-210555.md](../../docs/qa/journeylab/load-20261128-210555.md)
- [docs/qa/journeylab/load-20261128-214048.json](../../docs/qa/journeylab/load-20261128-214048.json)
- [docs/qa/journeylab/load-20261128-214048.md](../../docs/qa/journeylab/load-20261128-214048.md)
- [docs/qa/journeylab/load-20261128-220940.json](../../docs/qa/journeylab/load-20261128-220940.json)
- [docs/qa/journeylab/load-20261128-220940.md](../../docs/qa/journeylab/load-20261128-220940.md)
- [docs/qa/journeylab/load-20261129-173829.json](../../docs/qa/journeylab/load-20261129-173829.json)
- [docs/qa/journeylab/load-20261129-173829.md](../../docs/qa/journeylab/load-20261129-173829.md)
- [docs/qa/journeylab/load-20261216-104535.json](../../docs/qa/journeylab/load-20261216-104535.json)
- [docs/qa/journeylab/load-20261216-104535.md](../../docs/qa/journeylab/load-20261216-104535.md)
- [docs/qa/journeylab/load-20261217-013356.json](../../docs/qa/journeylab/load-20261217-013356.json)
- [docs/qa/journeylab/load-20261217-013356.md](../../docs/qa/journeylab/load-20261217-013356.md)
- [docs/qa/journeylab/load-20261217-020253.json](../../docs/qa/journeylab/load-20261217-020253.json)
- [docs/qa/journeylab/load-20261217-020253.md](../../docs/qa/journeylab/load-20261217-020253.md)
- [docs/qa/journeylab/soak-20261110-174358.json](../../docs/qa/journeylab/soak-20261110-174358.json)
- [docs/qa/journeylab/soak-20261110-174358.md](../../docs/qa/journeylab/soak-20261110-174358.md)
- [docs/qa/journeylab/soak-20261128-043756.json](../../docs/qa/journeylab/soak-20261128-043756.json)
- [docs/qa/journeylab/soak-20261128-043756.md](../../docs/qa/journeylab/soak-20261128-043756.md)
- [docs/qa/module-manifest-ui.cjs](../../docs/qa/module-manifest-ui.cjs)
- [docs/qa/perf-budget-gate.test.cjs](../../docs/qa/perf-budget-gate.test.cjs)
- [docs/qa/perf-budget.cjs](../../docs/qa/perf-budget.cjs)
- [docs/qa/perf-budgets.json](../../docs/qa/perf-budgets.json)
- [docs/qa/run_maturity_audit.py](../../docs/qa/run_maturity_audit.py)
- [docs/qa/run_maturity_suites.py](../../docs/qa/run_maturity_suites.py)
- [docs/qa/settings-test-report-1-2026-12-22.md](../../docs/qa/settings-test-report-1-2026-12-22.md)
- [docs/qa/settings-test-report-2-2026-12-22.md](../../docs/qa/settings-test-report-2-2026-12-22.md)
- [docs/qa/shared-correctness.cjs](../../docs/qa/shared-correctness.cjs)
- [docs/qa/state-contract.cjs](../../docs/qa/state-contract.cjs)
- [docs/qa/summarize_maturity_audit.py](../../docs/qa/summarize_maturity_audit.py)
- [docs/qa/task-scorecard.md](../../docs/qa/task-scorecard.md)
- [docs/qa/verification-strategy.md](../../docs/qa/verification-strategy.md)
- [docs/qa/xss-sink-scan.cjs](../../docs/qa/xss-sink-scan.cjs)
- [docs/record-ask.ps1](../../docs/record-ask.ps1)
- [docs/requirements/business-requirements.md](../../docs/requirements/business-requirements.md)
- [docs/requirements/control-requirements.md](../../docs/requirements/control-requirements.md)
- [docs/requirements/modules/crm.md](../../docs/requirements/modules/crm.md)
- [docs/requirements/modules/finance.md](../../docs/requirements/modules/finance.md)
- [docs/requirements/modules/hr.md](../../docs/requirements/modules/hr.md)
- [docs/requirements/modules/inventory.md](../../docs/requirements/modules/inventory.md)
- [docs/requirements/modules/knowledge.md](../../docs/requirements/modules/knowledge.md)
- [docs/requirements/modules/manufacturing.md](../../docs/requirements/modules/manufacturing.md)
- [docs/requirements/modules/oms.md](../../docs/requirements/modules/oms.md)
- [docs/requirements/modules/pim.md](../../docs/requirements/modules/pim.md)
- [docs/requirements/modules/platform.md](../../docs/requirements/modules/platform.md)
- [docs/requirements/modules/pos.md](../../docs/requirements/modules/pos.md)
- [docs/requirements/modules/procurement.md](../../docs/requirements/modules/procurement.md)
- [docs/requirements/modules/returns.md](../../docs/requirements/modules/returns.md)
- [docs/requirements/modules/service.md](../../docs/requirements/modules/service.md)
- [docs/requirements/modules/wms.md](../../docs/requirements/modules/wms.md)
- [docs/requirements/nonfunctional-requirements.md](../../docs/requirements/nonfunctional-requirements.md)
- [docs/requirements/personas-and-processes.md](../../docs/requirements/personas-and-processes.md)
- [docs/requirements/product-requirements.md](../../docs/requirements/product-requirements.md)
- [docs/security/README.md](../../docs/security/README.md)
- [docs/security/access-control-policy.md](../../docs/security/access-control-policy.md)
- [docs/security/adr-session-topology.md](../../docs/security/adr-session-topology.md)
- [docs/security/assessment-register.md](../../docs/security/assessment-register.md)
- [docs/security/assurance-evidence-handling.md](../../docs/security/assurance-evidence-handling.md)
- [docs/security/atomicity-failure-injection.md](../../docs/security/atomicity-failure-injection.md)
- [docs/security/attack_surface.json](../../docs/security/attack_surface.json)
- [docs/security/audit-and-logging-policy.md](../../docs/security/audit-and-logging-policy.md)
- [docs/security/browser-boundary-inventory.md](../../docs/security/browser-boundary-inventory.md)
- [docs/security/browser-boundary-sink-classification.json](../../docs/security/browser-boundary-sink-classification.json)
- [docs/security/cert-in-log-inventory.md](../../docs/security/cert-in-log-inventory.md)
- [docs/security/command-catalog.md](../../docs/security/command-catalog.md)
- [docs/security/compliance-control-matrix.json](../../docs/security/compliance-control-matrix.json)
- [docs/security/compliance-control-matrix.md](../../docs/security/compliance-control-matrix.md)
- [docs/security/customer-security-pack.md](../../docs/security/customer-security-pack.md)
- [docs/security/dependency-inventory.md](../../docs/security/dependency-inventory.md)
- [docs/security/dependency-ledger.json](../../docs/security/dependency-ledger.json)
- [docs/security/gst-companies-act-controls.md](../../docs/security/gst-companies-act-controls.md)
- [docs/security/human-operations-and-social-engineering.md](../../docs/security/human-operations-and-social-engineering.md)
- [docs/security/idempotency-audit.md](../../docs/security/idempotency-audit.md)
- [docs/security/input-validation.md](../../docs/security/input-validation.md)
- [docs/security/insider-scenarios.md](../../docs/security/insider-scenarios.md)
- [docs/security/mfa-assurance-tiers.md](../../docs/security/mfa-assurance-tiers.md)
- [docs/security/operating-cadence.md](../../docs/security/operating-cadence.md)
- [docs/security/outside-in-verification-2026-09-08.md](../../docs/security/outside-in-verification-2026-09-08.md)
- [docs/security/risk-register.md](../../docs/security/risk-register.md)
- [docs/security/row-level-security-review.md](../../docs/security/row-level-security-review.md)
- [docs/security/secure-development-lifecycle.md](../../docs/security/secure-development-lifecycle.md)
- [docs/security/security-lessons.md](../../docs/security/security-lessons.md)
- [docs/security/security-weight-budget.md](../../docs/security/security-weight-budget.md)
- [docs/security/third-party-risk-register.md](../../docs/security/third-party-risk-register.md)
- [docs/security/threat-model.md](../../docs/security/threat-model.md)
- [docs/security/verification-standards-matrix.md](../../docs/security/verification-standards-matrix.md)
- [docs/security/vulnerability-disclosure-lifecycle.md](../../docs/security/vulnerability-disclosure-lifecycle.md)
- [docs/sop-video/coverage.md](../../docs/sop-video/coverage.md)
- [docs/sop-video/index.html](../../docs/sop-video/index.html)
- [docs/sop-video/project.json](../../docs/sop-video/project.json)
- [docs/sop-video/readme.md](../../docs/sop-video/readme.md)
- [docs/sop-video/scripts.md](../../docs/sop-video/scripts.md)
- [docs/sop-video/tools/assemble.cjs](../../docs/sop-video/tools/assemble.cjs)
- [docs/sop-video/tools/record.cjs](../../docs/sop-video/tools/record.cjs)
- [docs/sop-video/tools/scene-helpers.cjs](../../docs/sop-video/tools/scene-helpers.cjs)
- [docs/sop-video/tools/scenes-modules.cjs](../../docs/sop-video/tools/scenes-modules.cjs)
- [docs/sop-video/tools/scenes.cjs](../../docs/sop-video/tools/scenes.cjs)
- [docs/sop-video/tools/seed.cjs](../../docs/sop-video/tools/seed.cjs)
- [docs/sop-video/tools/serve.cjs](../../docs/sop-video/tools/serve.cjs)
- [docs/sop-video/tools/validate.cjs](../../docs/sop-video/tools/validate.cjs)
- [docs/sop-video/tools/video.test.cjs](../../docs/sop-video/tools/video.test.cjs)
- [docs/specs/reports/catalog_columns.tsv](../../docs/specs/reports/catalog_columns.tsv)
- [docs/specs/reports/catalog_reports.tsv](../../docs/specs/reports/catalog_reports.tsv)
- [docs/specs/reports/report_numbers.tsv](../../docs/specs/reports/report_numbers.tsv)
- [docs/test-docs-safety.ps1](../../docs/test-docs-safety.ps1)
- [docs/update-checklist-map.ps1](../../docs/update-checklist-map.ps1)
- [docs/update-docs.ps1](../../docs/update-docs.ps1)
- [engines/help_feedback.go](../../engines/help_feedback.go)
- [engines/help_feedback_report.go](../../engines/help_feedback_report.go)
- [internal/docgen/files.go](../../internal/docgen/files.go)
- [internal/kb/build.go](../../internal/kb/build.go)
- [internal/kb/content.go](../../internal/kb/content.go)
- [internal/kb/content/articles/abbreviations.html](../../internal/kb/content/articles/abbreviations.html)
- [internal/kb/content/articles/add-ons.html](../../internal/kb/content/articles/add-ons.html)
- [internal/kb/content/articles/appointment-calendar.html](../../internal/kb/content/articles/appointment-calendar.html)
- [internal/kb/content/articles/assets.html](../../internal/kb/content/articles/assets.html)
- [internal/kb/content/articles/audit-trail.html](../../internal/kb/content/articles/audit-trail.html)
- [internal/kb/content/articles/backup-and-restore.html](../../internal/kb/content/articles/backup-and-restore.html)
- [internal/kb/content/articles/channel-connectors.html](../../internal/kb/content/articles/channel-connectors.html)
- [internal/kb/content/articles/country-phone-rules.html](../../internal/kb/content/articles/country-phone-rules.html)
- [internal/kb/content/articles/courier-integrations.html](../../internal/kb/content/articles/courier-integrations.html)
- [internal/kb/content/articles/crm-loyalty.html](../../internal/kb/content/articles/crm-loyalty.html)
- [internal/kb/content/articles/custom-dashboards.html](../../internal/kb/content/articles/custom-dashboards.html)
- [internal/kb/content/articles/data-healer.html](../../internal/kb/content/articles/data-healer.html)
- [internal/kb/content/articles/easy-buying.html](../../internal/kb/content/articles/easy-buying.html)
- [internal/kb/content/articles/easy-customers.html](../../internal/kb/content/articles/easy-customers.html)
- [internal/kb/content/articles/easy-making.html](../../internal/kb/content/articles/easy-making.html)
- [internal/kb/content/articles/easy-money.html](../../internal/kb/content/articles/easy-money.html)
- [internal/kb/content/articles/easy-online-orders.html](../../internal/kb/content/articles/easy-online-orders.html)
- [internal/kb/content/articles/easy-people.html](../../internal/kb/content/articles/easy-people.html)
- [internal/kb/content/articles/easy-printing.html](../../internal/kb/content/articles/easy-printing.html)
- [internal/kb/content/articles/easy-problems.html](../../internal/kb/content/articles/easy-problems.html)
- [internal/kb/content/articles/easy-products.html](../../internal/kb/content/articles/easy-products.html)
- [internal/kb/content/articles/easy-reports.html](../../internal/kb/content/articles/easy-reports.html)
- [internal/kb/content/articles/easy-screens.html](../../internal/kb/content/articles/easy-screens.html)
- [internal/kb/content/articles/easy-selling.html](../../internal/kb/content/articles/easy-selling.html)
- [internal/kb/content/articles/easy-settings.html](../../internal/kb/content/articles/easy-settings.html)
- [internal/kb/content/articles/easy-start.html](../../internal/kb/content/articles/easy-start.html)
- [internal/kb/content/articles/easy-stock.html](../../internal/kb/content/articles/easy-stock.html)
- [internal/kb/content/articles/easy-warehouse.html](../../internal/kb/content/articles/easy-warehouse.html)
- [internal/kb/content/articles/error-code-reference-2.html](../../internal/kb/content/articles/error-code-reference-2.html)
- [internal/kb/content/articles/error-code-reference-3.html](../../internal/kb/content/articles/error-code-reference-3.html)
- [internal/kb/content/articles/error-code-reference-4.html](../../internal/kb/content/articles/error-code-reference-4.html)
- [internal/kb/content/articles/error-code-reference-5.html](../../internal/kb/content/articles/error-code-reference-5.html)
- [internal/kb/content/articles/error-code-reference.html](../../internal/kb/content/articles/error-code-reference.html)
- [internal/kb/content/articles/error-codes.html](../../internal/kb/content/articles/error-codes.html)
- [internal/kb/content/articles/expenses.html](../../internal/kb/content/articles/expenses.html)
- [internal/kb/content/articles/faq.html](../../internal/kb/content/articles/faq.html)
- [internal/kb/content/articles/finance-tax.html](../../internal/kb/content/articles/finance-tax.html)
- [internal/kb/content/articles/finding-your-way-around.html](../../internal/kb/content/articles/finding-your-way-around.html)
- [internal/kb/content/articles/first-login.html](../../internal/kb/content/articles/first-login.html)
- [internal/kb/content/articles/first-order.html](../../internal/kb/content/articles/first-order.html)
- [internal/kb/content/articles/glossary.html](../../internal/kb/content/articles/glossary.html)
- [internal/kb/content/articles/guide.html](../../internal/kb/content/articles/guide.html)
- [internal/kb/content/articles/how-a-sale-works.html](../../internal/kb/content/articles/how-a-sale-works.html)
- [internal/kb/content/articles/how-buying-works.html](../../internal/kb/content/articles/how-buying-works.html)
- [internal/kb/content/articles/hr-payroll.html](../../internal/kb/content/articles/hr-payroll.html)
- [internal/kb/content/articles/incident-response.html](../../internal/kb/content/articles/incident-response.html)
- [internal/kb/content/articles/inventory-wms-operations.html](../../internal/kb/content/articles/inventory-wms-operations.html)
- [internal/kb/content/articles/journey-admin.html](../../internal/kb/content/articles/journey-admin.html)
- [internal/kb/content/articles/journey-cashier.html](../../internal/kb/content/articles/journey-cashier.html)
- [internal/kb/content/articles/journey-category-manager.html](../../internal/kb/content/articles/journey-category-manager.html)
- [internal/kb/content/articles/journey-finance.html](../../internal/kb/content/articles/journey-finance.html)
- [internal/kb/content/articles/journey-store-manager.html](../../internal/kb/content/articles/journey-store-manager.html)
- [internal/kb/content/articles/journey-warehouse-operator.html](../../internal/kb/content/articles/journey-warehouse-operator.html)
- [internal/kb/content/articles/keyboard-shortcuts.html](../../internal/kb/content/articles/keyboard-shortcuts.html)
- [internal/kb/content/articles/loading-dock.html](../../internal/kb/content/articles/loading-dock.html)
- [internal/kb/content/articles/manufacturing-mrp.html](../../internal/kb/content/articles/manufacturing-mrp.html)
- [internal/kb/content/articles/network-planning.html](../../internal/kb/content/articles/network-planning.html)
- [internal/kb/content/articles/oms-order-management.html](../../internal/kb/content/articles/oms-order-management.html)
- [internal/kb/content/articles/open-a-shop-and-make-your-first-sale.html](../../internal/kb/content/articles/open-a-shop-and-make-your-first-sale.html)
- [internal/kb/content/articles/pim-product-groups.html](../../internal/kb/content/articles/pim-product-groups.html)
- [internal/kb/content/articles/pim-pxm.html](../../internal/kb/content/articles/pim-pxm.html)
- [internal/kb/content/articles/place-hold.html](../../internal/kb/content/articles/place-hold.html)
- [internal/kb/content/articles/platform-control-panel.html](../../internal/kb/content/articles/platform-control-panel.html)
- [internal/kb/content/articles/pos-operations.html](../../internal/kb/content/articles/pos-operations.html)
- [internal/kb/content/articles/printing-stickers-and-documents.html](../../internal/kb/content/articles/printing-stickers-and-documents.html)
- [internal/kb/content/articles/privacy-approvals.html](../../internal/kb/content/articles/privacy-approvals.html)
- [internal/kb/content/articles/procurement.html](../../internal/kb/content/articles/procurement.html)
- [internal/kb/content/articles/progress.html](../../internal/kb/content/articles/progress.html)
- [internal/kb/content/articles/public-api-actions-reports-webhooks.html](../../internal/kb/content/articles/public-api-actions-reports-webhooks.html)
- [internal/kb/content/articles/public-api-authentication.html](../../internal/kb/content/articles/public-api-authentication.html)
- [internal/kb/content/articles/public-api-idempotency.html](../../internal/kb/content/articles/public-api-idempotency.html)
- [internal/kb/content/articles/public-api-records.html](../../internal/kb/content/articles/public-api-records.html)
- [internal/kb/content/articles/purchase-contracts-and-service-entries.html](../../internal/kb/content/articles/purchase-contracts-and-service-entries.html)
- [internal/kb/content/articles/release-notes.html](../../internal/kb/content/articles/release-notes.html)
- [internal/kb/content/articles/report-catalog-2.html](../../internal/kb/content/articles/report-catalog-2.html)
- [internal/kb/content/articles/report-catalog-3.html](../../internal/kb/content/articles/report-catalog-3.html)
- [internal/kb/content/articles/report-catalog-4.html](../../internal/kb/content/articles/report-catalog-4.html)
- [internal/kb/content/articles/report-catalog-5.html](../../internal/kb/content/articles/report-catalog-5.html)
- [internal/kb/content/articles/report-catalog-6.html](../../internal/kb/content/articles/report-catalog-6.html)
- [internal/kb/content/articles/report-catalog.html](../../internal/kb/content/articles/report-catalog.html)
- [internal/kb/content/articles/returns-and-refunds.html](../../internal/kb/content/articles/returns-and-refunds.html)
- [internal/kb/content/articles/rf-lot-and-serial.html](../../internal/kb/content/articles/rf-lot-and-serial.html)
- [internal/kb/content/articles/role-journeys-overview.html](../../internal/kb/content/articles/role-journeys-overview.html)
- [internal/kb/content/articles/security-approvals.html](../../internal/kb/content/articles/security-approvals.html)
- [internal/kb/content/articles/settings-and-configuration.html](../../internal/kb/content/articles/settings-and-configuration.html)
- [internal/kb/content/articles/shopify.html](../../internal/kb/content/articles/shopify.html)
- [internal/kb/content/articles/sortation.html](../../internal/kb/content/articles/sortation.html)
- [internal/kb/content/articles/subscription.html](../../internal/kb/content/articles/subscription.html)
- [internal/kb/content/articles/supplier-portal.html](../../internal/kb/content/articles/supplier-portal.html)
- [internal/kb/content/articles/traceability-batch-serial.html](../../internal/kb/content/articles/traceability-batch-serial.html)
- [internal/kb/content/articles/troubleshooting-index.html](../../internal/kb/content/articles/troubleshooting-index.html)
- [internal/kb/content/articles/unlock-in-seconds.html](../../internal/kb/content/articles/unlock-in-seconds.html)
- [internal/kb/content/articles/using-task-help.html](../../internal/kb/content/articles/using-task-help.html)
- [internal/kb/content/articles/what-is-this-system.html](../../internal/kb/content/articles/what-is-this-system.html)
- [internal/kb/content/articles/wms-start-here.html](../../internal/kb/content/articles/wms-start-here.html)
- [internal/kb/content/articles/workflows.html](../../internal/kb/content/articles/workflows.html)
- [internal/kb/content/articles/yard-board.html](../../internal/kb/content/articles/yard-board.html)
- [internal/kb/content/img/contract-new.webp](../../internal/kb/content/img/contract-new.webp)
- [internal/kb/content/img/cycle-count.webp](../../internal/kb/content/img/cycle-count.webp)
- [internal/kb/content/img/expense-claim-new.webp](../../internal/kb/content/img/expense-claim-new.webp)
- [internal/kb/content/img/gate-entry-new.webp](../../internal/kb/content/img/gate-entry-new.webp)
- [internal/kb/content/img/grn-new.webp](../../internal/kb/content/img/grn-new.webp)
- [internal/kb/content/img/journal-voucher-new.webp](../../internal/kb/content/img/journal-voucher-new.webp)
- [internal/kb/content/img/loyalty.webp](../../internal/kb/content/img/loyalty.webp)
- [internal/kb/content/img/oms-order-new.webp](../../internal/kb/content/img/oms-order-new.webp)
- [internal/kb/content/img/po-composer.webp](../../internal/kb/content/img/po-composer.webp)
- [internal/kb/content/img/pos-sale.webp](../../internal/kb/content/img/pos-sale.webp)
- [internal/kb/content/img/prefix-config-new.webp](../../internal/kb/content/img/prefix-config-new.webp)
- [internal/kb/content/img/product-group-new.webp](../../internal/kb/content/img/product-group-new.webp)
- [internal/kb/content/img/production-order-new.webp](../../internal/kb/content/img/production-order-new.webp)
- [internal/kb/content/img/purchase-return-new.webp](../../internal/kb/content/img/purchase-return-new.webp)
- [internal/kb/content/img/requisition-new.webp](../../internal/kb/content/img/requisition-new.webp)
- [internal/kb/content/img/rfq-new.webp](../../internal/kb/content/img/rfq-new.webp)
- [internal/kb/content/img/service-entry-new.webp](../../internal/kb/content/img/service-entry-new.webp)
- [internal/kb/content/img/transfer-new.webp](../../internal/kb/content/img/transfer-new.webp)
- [internal/kb/content/img/vendor-invoice-new.webp](../../internal/kb/content/img/vendor-invoice-new.webp)
- [internal/kb/content/index.json](../../internal/kb/content/index.json)
- [internal/kb/content/search.json](../../internal/kb/content/search.json)
- [internal/kb/drift.go](../../internal/kb/drift.go)
- [internal/kb/manuals.go](../../internal/kb/manuals.go)
- [internal/kb/markdown.go](../../internal/kb/markdown.go)
- [internal/repolayout/doc.go](../../internal/repolayout/doc.go)
- [internal/repolayout/testdata/legacy-names.txt](../../internal/repolayout/testdata/legacy-names.txt)
- [internal/server/handlers_help.go](../../internal/server/handlers_help.go)

</details>

#### The Brain Map (this)

The map you are reading and the generator that draws it. brain.map.json is the only hand-edited part; brain-map.md and brain.html are output. Filed as its own region so the brain contains a description of itself, and so a change to the generator shows up in the diagram like any other change.

**Most connected symbols**

- `main()` — [cmd/brainmap/main.go](../../cmd/brainmap/main.go#L280) · degree 10
- `mdCtx` — [cmd/brainmap/main.go](../../cmd/brainmap/main.go#L727) · degree 10
- `brainData` — [cmd/brainmap/main.go](../../cmd/brainmap/main.go#L167) · degree 9
- `renderMarkdown()` — [cmd/brainmap/main.go](../../cmd/brainmap/main.go#L748) · degree 9
- `brainMap` — [cmd/brainmap/main.go](../../cmd/brainmap/main.go#L49) · degree 8
- `build()` — [cmd/brainmap/main.go](../../cmd/brainmap/main.go#L508) · degree 8

**Wired to**

- → **Project Documentation** — 350 relationships, 1 inferred
- → **Build, Deploy & Operate** — 3 relationships, all extracted
- → **Extension Platform** — 2 relationships, 1 inferred
- → **HTTP Edge & Middleware** — 1 relationship, 1 inferred
- → **Event Outbox & Async Job Runner** — 1 relationship, 1 inferred
- → **Security Baseline & Attack Surface** — 1 relationship, all extracted
- → **Project Documentation** — declared: keeps in sync
- ← **Project Documentation** — 3 relationships, all extracted

<details><summary>7 files</summary>

- [cmd/brainmap/brain.tmpl.html](../../cmd/brainmap/brain.tmpl.html)
- [cmd/brainmap/main.go](../../cmd/brainmap/main.go)
- [docs/brain/README.md](../../docs/brain/README.md)
- [docs/brain/brain-map.md](../../docs/brain/brain-map.md)
- [docs/brain/brain.html](../../docs/brain/brain.html)
- [docs/brain/brain.map.json](../../docs/brain/brain.map.json)
- [docs/brain/update-brain.ps1](../../docs/brain/update-brain.ps1)

</details>

### Motor Cortex — Build & Delivery

*How the system actually moves: build, migrate, promote, back up, restore.*

#### Build, Deploy & Operate

manage.ps1 (start/stop/backup/restore/drill), promote.ps1 (worktree → build → migrate → restart, with a red-build gate and rollback), the deploy scripts, CI, and one-shot maintenance commands.

**Most connected symbols**

- `referenceFiles()` — [cmd/gendocs/main.go](../../cmd/gendocs/main.go#L128) · degree 17
- `pageInventoryFiles()` — [cmd/gendocs/pages.go](../../cmd/gendocs/pages.go#L44) · degree 16
- `Send-Tg()` — [release/scripts/Watch-Telegram.ps1](../../release/scripts/Watch-Telegram.ps1#L250) · degree 15
- `Invoke-Action()` — [scripts/manage.ps1](../../scripts/manage.ps1#L614) · degree 13
- `scorecardFiles()` — [cmd/gendocs/scorecard.go](../../cmd/gendocs/scorecard.go#L39) · degree 13
- `Invoke-DeskCommand()` — [release/scripts/Watch-Telegram.ps1](../../release/scripts/Watch-Telegram.ps1#L441) · degree 10

**Wired to**

- → **Identity, RBAC & MFA** — 16 relationships, 9 inferred
- → **Project Documentation** — 15 relationships, 11 inferred
- → **Event Outbox & Async Job Runner** — 9 relationships, 9 inferred
- → **HTTP Edge & Middleware** — 5 relationships, 5 inferred
- → **Persistence & Migrations** — 5 relationships, 5 inferred
- → **Security Baseline & Attack Surface** — 4 relationships, 4 inferred
- → **Reporting Engine** — 3 relationships, 3 inferred
- → **Error & Message Catalog** — 2 relationships, 2 inferred
- ← **Project Documentation** — 8 relationships, 1 inferred
- ← **The Brain Map (this)** — 3 relationships, all extracted
- ← **Extension Platform** — 1 relationship, 1 inferred
- ← **Product Information (PIM)** — 1 relationship, 1 inferred
- ← **Tenancy, Packaging & Settings** — 1 relationship, 1 inferred
- ← **SPA Shell** — 1 relationship, 1 inferred

<details><summary>93 files</summary>

- [.dockerignore](../../.dockerignore)
- [.gitattributes](../../.gitattributes)
- [.github/CODEOWNERS](../../.github/CODEOWNERS)
- [.github/pull_request_template.md](../../.github/pull_request_template.md)
- [.github/workflows/ci.yml](../../.github/workflows/ci.yml)
- [.github/workflows/documentation-health.yml](../../.github/workflows/documentation-health.yml)
- [.github/workflows/release.yml](../../.github/workflows/release.yml)
- [.gitignore](../../.gitignore)
- [Dockerfile](../../Dockerfile)
- [cmd/gendocs/assurance.go](../../cmd/gendocs/assurance.go)
- [cmd/gendocs/capability_maturity.go](../../cmd/gendocs/capability_maturity.go)
- [cmd/gendocs/command_catalog.go](../../cmd/gendocs/command_catalog.go)
- [cmd/gendocs/dictionary.go](../../cmd/gendocs/dictionary.go)
- [cmd/gendocs/journeys.go](../../cmd/gendocs/journeys.go)
- [cmd/gendocs/kbdocs.go](../../cmd/gendocs/kbdocs.go)
- [cmd/gendocs/main.go](../../cmd/gendocs/main.go)
- [cmd/gendocs/pages.go](../../cmd/gendocs/pages.go)
- [cmd/gendocs/regression_index.go](../../cmd/gendocs/regression_index.go)
- [cmd/gendocs/release_notes.go](../../cmd/gendocs/release_notes.go)
- [cmd/gendocs/scorecard.go](../../cmd/gendocs/scorecard.go)
- [cmd/gendocs/scorecard_drills.go](../../cmd/gendocs/scorecard_drills.go)
- [cmd/minttoken/main.go](../../cmd/minttoken/main.go)
- [cmd/releasebudget/main.go](../../cmd/releasebudget/main.go)
- [cmd/reset_mfa/main.go](../../cmd/reset_mfa/main.go)
- [cmd/snapshot_tenant_config/main.go](../../cmd/snapshot_tenant_config/main.go)
- [deploy/Caddyfile](../../deploy/Caddyfile)
- [deploy/Caddyfile.holding](../../deploy/Caddyfile.holding)
- [deploy/README.md](../../deploy/README.md)
- [deploy/backup-job/Dockerfile](../../deploy/backup-job/Dockerfile)
- [deploy/backup.sh](../../deploy/backup.sh)
- [deploy/deploy.ps1](../../deploy/deploy.ps1)
- [deploy/enable_tls.sh](../../deploy/enable_tls.sh)
- [deploy/erp.env.example](../../deploy/erp.env.example)
- [deploy/erp.service](../../deploy/erp.service)
- [deploy/install_backup_cron.sh](../../deploy/install_backup_cron.sh)
- [deploy/install_cleanup_cron.sh](../../deploy/install_cleanup_cron.sh)
- [deploy/install_pitr.sh](../../deploy/install_pitr.sh)
- [deploy/install_service_unit.sh](../../deploy/install_service_unit.sh)
- [deploy/migrate.sh](../../deploy/migrate.sh)
- [deploy/pitr.sh](../../deploy/pitr.sh)
- [deploy/postgres_harden.sql](../../deploy/postgres_harden.sql)
- [deploy/remote_deploy.sh](../../deploy/remote_deploy.sh)
- [deploy/rename_database.sh](../../deploy/rename_database.sh)
- [deploy/restore_drill.sh](../../deploy/restore_drill.sh)
- [deploy/restore_media.sh](../../deploy/restore_media.sh)
- [deploy/server_cleanup.sh](../../deploy/server_cleanup.sh)
- [docker-compose.yml](../../docker-compose.yml)
- [go.mod](../../go.mod)
- [go.sum](../../go.sum)
- [railway.json](../../railway.json)
- [release/Approve.cmd](../../release/Approve.cmd)
- [release/Cleanup.cmd](../../release/Cleanup.cmd)
- [release/Deploy.cmd](../../release/Deploy.cmd)
- [release/README.md](../../release/README.md)
- [release/Release.cmd](../../release/Release.cmd)
- [release/channel.txt](../../release/channel.txt)
- [release/config.json](../../release/config.json)
- [release/evidence/backup_restore.json](../../release/evidence/backup_restore.json)
- [release/exceptions.json](../../release/exceptions.json)
- [release/gate-policy.json](../../release/gate-policy.json)
- [release/guard-tests.txt](../../release/guard-tests.txt)
- [release/scripts/Approve-SecurityAck.ps1](../../release/scripts/Approve-SecurityAck.ps1)
- [release/scripts/BoardCommon.ps1](../../release/scripts/BoardCommon.ps1)
- [release/scripts/Invoke-BrainRedraw.ps1](../../release/scripts/Invoke-BrainRedraw.ps1)
- [release/scripts/Invoke-Cleanup.ps1](../../release/scripts/Invoke-Cleanup.ps1)
- [release/scripts/Invoke-Deploy.ps1](../../release/scripts/Invoke-Deploy.ps1)
- [release/scripts/Invoke-GuardTests.ps1](../../release/scripts/Invoke-GuardTests.ps1)
- [release/scripts/Invoke-ReadyCheck.ps1](../../release/scripts/Invoke-ReadyCheck.ps1)
- [release/scripts/Invoke-Release.ps1](../../release/scripts/Invoke-Release.ps1)
- [release/scripts/Invoke-TestShard.ps1](../../release/scripts/Invoke-TestShard.ps1)
- [release/scripts/ReleaseCommon.ps1](../../release/scripts/ReleaseCommon.ps1)
- [release/scripts/Set-Card.ps1](../../release/scripts/Set-Card.ps1)
- [release/scripts/Set-Freeze.ps1](../../release/scripts/Set-Freeze.ps1)
- [release/scripts/Set-PhoneNotice.ps1](../../release/scripts/Set-PhoneNotice.ps1)
- [release/scripts/Show-Board.ps1](../../release/scripts/Show-Board.ps1)
- [release/scripts/Update-RecordsDocs.ps1](../../release/scripts/Update-RecordsDocs.ps1)
- [release/scripts/Watch-Telegram.ps1](../../release/scripts/Watch-Telegram.ps1)
- [release/scripts/board-guard.js](../../release/scripts/board-guard.js)
- [release/scripts/graphify_update.py](../../release/scripts/graphify_update.py)
- [release/security-floor.txt](../../release/security-floor.txt)
- [release/signing.pub](../../release/signing.pub)
- [release/test-times.json](../../release/test-times.json)
- [scripts/audit_master_id_code_drift.sql](../../scripts/audit_master_id_code_drift.sql)
- [scripts/build-guide-atlas.mjs](../../scripts/build-guide-atlas.mjs)
- [scripts/environments.json](../../scripts/environments.json)
- [scripts/gen_cities.py](../../scripts/gen_cities.py)
- [scripts/gen_error_catalog.py](../../scripts/gen_error_catalog.py)
- [scripts/gen_pin_directory.py](../../scripts/gen_pin_directory.py)
- [scripts/manage.ps1](../../scripts/manage.ps1)
- [scripts/promote.ps1](../../scripts/promote.ps1)
- [scripts/rename_database_mock.sh](../../scripts/rename_database_mock.sh)
- [scripts/unlock-user.ps1](../../scripts/unlock-user.ps1)
- [scripts/verify-connector-live.ps1](../../scripts/verify-connector-live.ps1)

</details>

### Cerebellum — Verification

*Balance and correction. Kept out of the wiring diagrams on purpose — tests touch everything, so drawing them would grey out every real edge.*

#### Test Suite

Every *_test.go in the tree plus the shared test-DB fixture. Deliberately excluded from the wiring diagrams (diagram: false) — tests call into every region, so including them would drown out the real structure.

**Most connected symbols**

- `testConnStr()` — [engines/testdb_test.go](../../engines/testdb_test.go#L24) · degree 888
- `dropLifecycleTenant()` — [engines/tenant_lifecycle_test.go](../../engines/tenant_lifecycle_test.go#L24) · degree 265
- `uniqueLifecycleTenant()` — [engines/tenant_lifecycle_test.go](../../engines/tenant_lifecycle_test.go#L18) · degree 261
- `testConnStr()` — [internal/server/testdb_test.go](../../internal/server/testdb_test.go#L15) · degree 258
- `newMC1481()` — [engines/moving_cost_test.go](../../engines/moving_cost_test.go#L26) · degree 132
- `stage140Tenant()` — [engines/guide_enhancement_till_close_test.go](../../engines/guide_enhancement_till_close_test.go#L12) · degree 81

<details><summary>1268 files</summary>

- [cmd/doclint/capabilities_test.go](../../cmd/doclint/capabilities_test.go)
- [cmd/doclint/external_test.go](../../cmd/doclint/external_test.go)
- [cmd/doclint/main_test.go](../../cmd/doclint/main_test.go)
- [cmd/epicledger/main_test.go](../../cmd/epicledger/main_test.go)
- [cmd/gendocs/assurance_test.go](../../cmd/gendocs/assurance_test.go)
- [cmd/gendocs/capability_maturity_test.go](../../cmd/gendocs/capability_maturity_test.go)
- [cmd/gendocs/command_catalog_test.go](../../cmd/gendocs/command_catalog_test.go)
- [cmd/gendocs/dictionary_test.go](../../cmd/gendocs/dictionary_test.go)
- [cmd/gendocs/finding_register_test.go](../../cmd/gendocs/finding_register_test.go)
- [cmd/gendocs/journeys_test.go](../../cmd/gendocs/journeys_test.go)
- [cmd/gendocs/main_test.go](../../cmd/gendocs/main_test.go)
- [cmd/gendocs/pages_test.go](../../cmd/gendocs/pages_test.go)
- [cmd/gendocs/release_notes_test.go](../../cmd/gendocs/release_notes_test.go)
- [cmd/gendocs/scorecard_test.go](../../cmd/gendocs/scorecard_test.go)
- [cmd/installcheck/installcheck_test.go](../../cmd/installcheck/installcheck_test.go)
- [cmd/journeylab/journeylab_test.go](../../cmd/journeylab/journeylab_test.go)
- [cmd/journeylab/load_test.go](../../cmd/journeylab/load_test.go)
- [cmd/releasebudget/main_test.go](../../cmd/releasebudget/main_test.go)
- [cmd/releasesign/main_test.go](../../cmd/releasesign/main_test.go)
- [cmd/releasever/security_floor_test.go](../../cmd/releasever/security_floor_test.go)
- [cmd/securityimpact/main_test.go](../../cmd/securityimpact/main_test.go)
- [cmd/stateforecast/main_test.go](../../cmd/stateforecast/main_test.go)
- [cmd/synthtenant/sandbox_test.go](../../cmd/synthtenant/sandbox_test.go)
- [cmd/upgradegate/main_test.go](../../cmd/upgradegate/main_test.go)
- [db/migrate_checksum_test.go](../../db/migrate_checksum_test.go)
- [db/migrate_fuzz_test.go](../../db/migrate_fuzz_test.go)
- [db/migrate_test.go](../../db/migrate_test.go)
- [db/query_cancel_test.go](../../db/query_cancel_test.go)
- [db/tenant_schema_cache_test.go](../../db/tenant_schema_cache_test.go)
- [db/tenant_schema_sync_test.go](../../db/tenant_schema_sync_test.go)
- [engines/abuse_tender_bank_test.go](../../engines/abuse_tender_bank_test.go)
- [engines/accounting_periods_test.go](../../engines/accounting_periods_test.go)
- [engines/acquirer_upi_statements_test.go](../../engines/acquirer_upi_statements_test.go)
- [engines/acquirer_upi_unconfirmed_bills_test.go](../../engines/acquirer_upi_unconfirmed_bills_test.go)
- [engines/action_only_status_test.go](../../engines/action_only_status_test.go)
- [engines/addons_notes_test.go](../../engines/addons_notes_test.go)
- [engines/addons_sdk_test.go](../../engines/addons_sdk_test.go)
- [engines/addons_test.go](../../engines/addons_test.go)
- [engines/adjustment_test.go](../../engines/adjustment_test.go)
- [engines/admin_role_test.go](../../engines/admin_role_test.go)
- [engines/adversarial_currency_uom_test.go](../../engines/adversarial_currency_uom_test.go)
- [engines/adversarial_invariants_test.go](../../engines/adversarial_invariants_test.go)
- [engines/advice_score_test.go](../../engines/advice_score_test.go)
- [engines/alerting_test.go](../../engines/alerting_test.go)
- [engines/api_access_e2e_test.go](../../engines/api_access_e2e_test.go)
- [engines/api_access_test.go](../../engines/api_access_test.go)
- [engines/api_access_wave2_test.go](../../engines/api_access_wave2_test.go)
- [engines/api_credential_policy_test.go](../../engines/api_credential_policy_test.go)
- [engines/approval_batch_test.go](../../engines/approval_batch_test.go)
- [engines/approval_concurrency_test.go](../../engines/approval_concurrency_test.go)
- [engines/approval_own_decisions_test.go](../../engines/approval_own_decisions_test.go)
- [engines/approval_reminders_test.go](../../engines/approval_reminders_test.go)
- [engines/approval_self_approval_test.go](../../engines/approval_self_approval_test.go)
- [engines/approval_self_decision_test.go](../../engines/approval_self_decision_test.go)
- [engines/approval_send_back_test.go](../../engines/approval_send_back_test.go)
- [engines/approval_sod_test.go](../../engines/approval_sod_test.go)
- [engines/approval_threshold_split_test.go](../../engines/approval_threshold_split_test.go)
- [engines/asset_adjustment_test.go](../../engines/asset_adjustment_test.go)
- [engines/asset_control_reports_test.go](../../engines/asset_control_reports_test.go)
- [engines/asset_count_test.go](../../engines/asset_count_test.go)
- [engines/asset_cwip_test.go](../../engines/asset_cwip_test.go)
- [engines/asset_depreciation_methods_test.go](../../engines/asset_depreciation_methods_test.go)
- [engines/asset_depreciation_test.go](../../engines/asset_depreciation_test.go)
- [engines/asset_gst_test.go](../../engines/asset_gst_test.go)
- [engines/asset_items_test.go](../../engines/asset_items_test.go)
- [engines/asset_lease_test.go](../../engines/asset_lease_test.go)
- [engines/asset_meter_test.go](../../engines/asset_meter_test.go)
- [engines/asset_tags_test.go](../../engines/asset_tags_test.go)
- [engines/asset_tax_book_test.go](../../engines/asset_tax_book_test.go)
- [engines/asset_transfer_lock_test.go](../../engines/asset_transfer_lock_test.go)
- [engines/atomicity_commands_test.go](../../engines/atomicity_commands_test.go)
- [engines/atomicity_fi_harness_test.go](../../engines/atomicity_fi_harness_test.go)
- [engines/atomicity_ledger_test.go](../../engines/atomicity_ledger_test.go)
- [engines/attachments_grn_evidence_test.go](../../engines/attachments_grn_evidence_test.go)
- [engines/attachments_type_rules_test.go](../../engines/attachments_type_rules_test.go)
- [engines/attribute_library_test.go](../../engines/attribute_library_test.go)
- [engines/audit_actor_test.go](../../engines/audit_actor_test.go)
- [engines/audit_archive_test.go](../../engines/audit_archive_test.go)
- [engines/audit_evidence_test.go](../../engines/audit_evidence_test.go)
- [engines/audit_key_custody_bld053_test.go](../../engines/audit_key_custody_bld053_test.go)
- [engines/audit_seal_legacy_test.go](../../engines/audit_seal_legacy_test.go)
- [engines/audit_trail_report_test.go](../../engines/audit_trail_report_test.go)
- [engines/auth_claim_injection_test.go](../../engines/auth_claim_injection_test.go)
- [engines/auth_sessions_test.go](../../engines/auth_sessions_test.go)
- [engines/availability_network_test.go](../../engines/availability_network_test.go)
- [engines/b2b_pricing_test.go](../../engines/b2b_pricing_test.go)
- [engines/backdated_posting_test.go](../../engines/backdated_posting_test.go)
- [engines/background_error_log_test.go](../../engines/background_error_log_test.go)
- [engines/backorder_list_test.go](../../engines/backorder_list_test.go)
- [engines/backup_freshness_test.go](../../engines/backup_freshness_test.go)
- [engines/backup_offsite_test.go](../../engines/backup_offsite_test.go)
- [engines/backup_pitr_test.go](../../engines/backup_pitr_test.go)
- [engines/bank_part_match_test.go](../../engines/bank_part_match_test.go)
- [engines/barcode_policy_test.go](../../engines/barcode_policy_test.go)
- [engines/bin_generator_test.go](../../engines/bin_generator_test.go)
- [engines/bld017_economic_properties_test.go](../../engines/bld017_economic_properties_test.go)
- [engines/bld020_period_boundary_test.go](../../engines/bld020_period_boundary_test.go)
- [engines/bld031_provider_extension_contract_test.go](../../engines/bld031_provider_extension_contract_test.go)
- [engines/bld046_bounded_jobs_test.go](../../engines/bld046_bounded_jobs_test.go)
- [engines/bld046_request_cancellation_test.go](../../engines/bld046_request_cancellation_test.go)
- [engines/bld052_correlation_trace_test.go](../../engines/bld052_correlation_trace_test.go)
- [engines/bld052_incident_drill_test.go](../../engines/bld052_incident_drill_test.go)
- [engines/books_checks_tie_test.go](../../engines/books_checks_tie_test.go)
- [engines/books_every_path_test.go](../../engines/books_every_path_test.go)
- [engines/bounded_state_payload_query_test.go](../../engines/bounded_state_payload_query_test.go)
- [engines/bounded_state_tables_test.go](../../engines/bounded_state_tables_test.go)
- [engines/brand_restrictions_stage148_43_test.go](../../engines/brand_restrictions_stage148_43_test.go)
- [engines/branding_test.go](../../engines/branding_test.go)
- [engines/budgeting_test.go](../../engines/budgeting_test.go)
- [engines/bundles_test.go](../../engines/bundles_test.go)
- [engines/business_day_guard_test.go](../../engines/business_day_guard_test.go)
- [engines/business_day_test.go](../../engines/business_day_test.go)
- [engines/campaign_test.go](../../engines/campaign_test.go)
- [engines/capability_maturity_test.go](../../engines/capability_maturity_test.go)
- [engines/capability_use_test.go](../../engines/capability_use_test.go)
- [engines/channel_bigcommerce_redelivery_test.go](../../engines/channel_bigcommerce_redelivery_test.go)
- [engines/channel_bigcommerce_retry_test.go](../../engines/channel_bigcommerce_retry_test.go)
- [engines/channel_buffer_test.go](../../engines/channel_buffer_test.go)
- [engines/channel_credentials_rotation_test.go](../../engines/channel_credentials_rotation_test.go)
- [engines/channel_fba_test.go](../../engines/channel_fba_test.go)
- [engines/channel_file_test.go](../../engines/channel_file_test.go)
- [engines/channel_intake_test.go](../../engines/channel_intake_test.go)
- [engines/channel_listings_test.go](../../engines/channel_listings_test.go)
- [engines/channel_online_selling_test.go](../../engines/channel_online_selling_test.go)
- [engines/channel_order_status_test.go](../../engines/channel_order_status_test.go)
- [engines/channel_orders_test.go](../../engines/channel_orders_test.go)
- [engines/channel_shipping_test.go](../../engines/channel_shipping_test.go)
- [engines/channel_stock_price_test.go](../../engines/channel_stock_price_test.go)
- [engines/channel_sync_alerts_test.go](../../engines/channel_sync_alerts_test.go)
- [engines/channel_sync_guard_test.go](../../engines/channel_sync_guard_test.go)
- [engines/channel_test.go](../../engines/channel_test.go)
- [engines/charge_codes_test.go](../../engines/charge_codes_test.go)
- [engines/cities_test.go](../../engines/cities_test.go)
- [engines/client_removal_test.go](../../engines/client_removal_test.go)
- [engines/code128_test.go](../../engines/code128_test.go)
- [engines/command_key_commit_gap_test.go](../../engines/command_key_commit_gap_test.go)
- [engines/command_process_kill_test.go](../../engines/command_process_kill_test.go)
- [engines/command_spine_test.go](../../engines/command_spine_test.go)
- [engines/company_item_test.go](../../engines/company_item_test.go)
- [engines/confused_deputy_test.go](../../engines/confused_deputy_test.go)
- [engines/connector_amazon_listing_test.go](../../engines/connector_amazon_listing_test.go)
- [engines/connector_credential_list_test.go](../../engines/connector_credential_list_test.go)
- [engines/connector_credentials_test.go](../../engines/connector_credentials_test.go)
- [engines/connector_disconnect_test.go](../../engines/connector_disconnect_test.go)
- [engines/connector_platforms_test.go](../../engines/connector_platforms_test.go)
- [engines/connector_replay_test.go](../../engines/connector_replay_test.go)
- [engines/connector_shopify_sdk_test.go](../../engines/connector_shopify_sdk_test.go)
- [engines/connector_test.go](../../engines/connector_test.go)
- [engines/connector_unicommerce_test.go](../../engines/connector_unicommerce_test.go)
- [engines/consent_test.go](../../engines/consent_test.go)
- [engines/control_totals_test.go](../../engines/control_totals_test.go)
- [engines/costing_test.go](../../engines/costing_test.go)
- [engines/courier_amazon_easyship_test.go](../../engines/courier_amazon_easyship_test.go)
- [engines/courier_by_hand_test.go](../../engines/courier_by_hand_test.go)
- [engines/courier_idempotent_47118a_test.go](../../engines/courier_idempotent_47118a_test.go)
- [engines/courier_step_guard_47118b_test.go](../../engines/courier_step_guard_47118b_test.go)
- [engines/courier_test.go](../../engines/courier_test.go)
- [engines/creator_owned_test.go](../../engines/creator_owned_test.go)
- [engines/credit_control_test.go](../../engines/credit_control_test.go)
- [engines/credit_note_gst_test.go](../../engines/credit_note_gst_test.go)
- [engines/crm_analytics_test.go](../../engines/crm_analytics_test.go)
- [engines/crm_consent_age_test.go](../../engines/crm_consent_age_test.go)
- [engines/crm_coupon_rewards_test.go](../../engines/crm_coupon_rewards_test.go)
- [engines/crm_documents_owner_test.go](../../engines/crm_documents_owner_test.go)
- [engines/crm_feedback_test.go](../../engines/crm_feedback_test.go)
- [engines/crm_first_touch_test.go](../../engines/crm_first_touch_test.go)
- [engines/crm_lead_funnel_test.go](../../engines/crm_lead_funnel_test.go)
- [engines/crm_merge_resume_test.go](../../engines/crm_merge_resume_test.go)
- [engines/crm_meta_ads_test.go](../../engines/crm_meta_ads_test.go)
- [engines/crm_meta_campaign_sales_test.go](../../engines/crm_meta_campaign_sales_test.go)
- [engines/crm_meta_lead_journey_test.go](../../engines/crm_meta_lead_journey_test.go)
- [engines/crm_meta_leads_test.go](../../engines/crm_meta_leads_test.go)
- [engines/crm_referral_codes_test.go](../../engines/crm_referral_codes_test.go)
- [engines/crm_referral_till_test.go](../../engines/crm_referral_till_test.go)
- [engines/crm_test.go](../../engines/crm_test.go)
- [engines/csv_safety_test.go](../../engines/csv_safety_test.go)
- [engines/currency_documents_test.go](../../engines/currency_documents_test.go)
- [engines/currency_fx_test.go](../../engines/currency_fx_test.go)
- [engines/custom_orders_stage148_36_test.go](../../engines/custom_orders_stage148_36_test.go)
- [engines/customer_advance_test.go](../../engines/customer_advance_test.go)
- [engines/customer_reference_test.go](../../engines/customer_reference_test.go)
- [engines/cycle_count_recount_test.go](../../engines/cycle_count_recount_test.go)
- [engines/dashboard_custom_test.go](../../engines/dashboard_custom_test.go)
- [engines/dashboard_datasets_test.go](../../engines/dashboard_datasets_test.go)
- [engines/dashboard_kpi_confidence_test.go](../../engines/dashboard_kpi_confidence_test.go)
- [engines/dashboard_kpi_contract_test.go](../../engines/dashboard_kpi_contract_test.go)
- [engines/dashboard_sales_test.go](../../engines/dashboard_sales_test.go)
- [engines/dashboard_test.go](../../engines/dashboard_test.go)
- [engines/data_classification_test.go](../../engines/data_classification_test.go)
- [engines/data_healer_bin_code_test.go](../../engines/data_healer_bin_code_test.go)
- [engines/data_healer_cashier_customers_test.go](../../engines/data_healer_cashier_customers_test.go)
- [engines/data_healer_company_items_test.go](../../engines/data_healer_company_items_test.go)
- [engines/data_healer_location_level_test.go](../../engines/data_healer_location_level_test.go)
- [engines/data_healer_master_ids_test.go](../../engines/data_healer_master_ids_test.go)
- [engines/data_healer_own_design_test.go](../../engines/data_healer_own_design_test.go)
- [engines/data_healer_printer_name_test.go](../../engines/data_healer_printer_name_test.go)
- [engines/data_healer_rename_test.go](../../engines/data_healer_rename_test.go)
- [engines/data_healer_staff_requests_test.go](../../engines/data_healer_staff_requests_test.go)
- [engines/data_healer_test.go](../../engines/data_healer_test.go)
- [engines/data_quality_queue_test.go](../../engines/data_quality_queue_test.go)
- [engines/data_retention_test.go](../../engines/data_retention_test.go)
- [engines/date_order_print_test.go](../../engines/date_order_print_test.go)
- [engines/day_end_test.go](../../engines/day_end_test.go)
- [engines/deferred_prepaid_test.go](../../engines/deferred_prepaid_test.go)
- [engines/department_budget_check_test.go](../../engines/department_budget_check_test.go)
- [engines/dependency_failure_test.go](../../engines/dependency_failure_test.go)
- [engines/doc_unusual_values_test.go](../../engines/doc_unusual_values_test.go)
- [engines/docid_test.go](../../engines/docid_test.go)
- [engines/doctype_field_suggest_test.go](../../engines/doctype_field_suggest_test.go)
- [engines/document_edit_window_test.go](../../engines/document_edit_window_test.go)
- [engines/document_mail_test.go](../../engines/document_mail_test.go)
- [engines/document_numbering_store_test.go](../../engines/document_numbering_store_test.go)
- [engines/document_numbering_test.go](../../engines/document_numbering_test.go)
- [engines/dropship_stage148_32_fix_test.go](../../engines/dropship_stage148_32_fix_test.go)
- [engines/dropship_stage148_32_test.go](../../engines/dropship_stage148_32_test.go)
- [engines/duplicate_checks_test.go](../../engines/duplicate_checks_test.go)
- [engines/duplicate_key_test.go](../../engines/duplicate_key_test.go)
- [engines/egress_crm_mail_4987_test.go](../../engines/egress_crm_mail_4987_test.go)
- [engines/einvoice_test.go](../../engines/einvoice_test.go)
- [engines/einvoice_till_test.go](../../engines/einvoice_till_test.go)
- [engines/engine_document_numbers_test.go](../../engines/engine_document_numbers_test.go)
- [engines/engines_test.go](../../engines/engines_test.go)
- [engines/environment_test.go](../../engines/environment_test.go)
- [engines/ewaybill_threshold_test.go](../../engines/ewaybill_threshold_test.go)
- [engines/expected_arrivals_stage148_34_test.go](../../engines/expected_arrivals_stage148_34_test.go)
- [engines/expense_bill_test.go](../../engines/expense_bill_test.go)
- [engines/expense_corporate_card_test.go](../../engines/expense_corporate_card_test.go)
- [engines/expense_project_service_test.go](../../engines/expense_project_service_test.go)
- [engines/expense_travel_request_test.go](../../engines/expense_travel_request_test.go)
- [engines/export_links_test.go](../../engines/export_links_test.go)
- [engines/extensions_test.go](../../engines/extensions_test.go)
- [engines/extensions_version_test.go](../../engines/extensions_version_test.go)
- [engines/failover_test.go](../../engines/failover_test.go)
- [engines/failure_modes_test.go](../../engines/failure_modes_test.go)
- [engines/field_cast_guard_test.go](../../engines/field_cast_guard_test.go)
- [engines/field_formats_test.go](../../engines/field_formats_test.go)
- [engines/field_number_range_test.go](../../engines/field_number_range_test.go)
- [engines/field_permissions_test.go](../../engines/field_permissions_test.go)
- [engines/field_semantics_test.go](../../engines/field_semantics_test.go)
- [engines/finance_bank_autopost_test.go](../../engines/finance_bank_autopost_test.go)
- [engines/finance_bank_line_entry_test.go](../../engines/finance_bank_line_entry_test.go)
- [engines/finance_books_retention_test.go](../../engines/finance_books_retention_test.go)
- [engines/finance_cash_position_test.go](../../engines/finance_cash_position_test.go)
- [engines/finance_close_rules_test.go](../../engines/finance_close_rules_test.go)
- [engines/finance_customer_write_off_test.go](../../engines/finance_customer_write_off_test.go)
- [engines/finance_exceptions_test.go](../../engines/finance_exceptions_test.go)
- [engines/finance_grni_test.go](../../engines/finance_grni_test.go)
- [engines/finance_month_close_test.go](../../engines/finance_month_close_test.go)
- [engines/finance_opening_balances_test.go](../../engines/finance_opening_balances_test.go)
- [engines/finance_payables_once_test.go](../../engines/finance_payables_once_test.go)
- [engines/finance_payment_links_test.go](../../engines/finance_payment_links_test.go)
- [engines/finance_period_close_reason_test.go](../../engines/finance_period_close_reason_test.go)
- [engines/finance_period_cutoff_test.go](../../engines/finance_period_cutoff_test.go)
- [engines/finance_posting_rules_test.go](../../engines/finance_posting_rules_test.go)
- [engines/finance_receipts_once_test.go](../../engines/finance_receipts_once_test.go)
- [engines/finance_schedule3_test.go](../../engines/finance_schedule3_test.go)
- [engines/finance_settlement_preview_test.go](../../engines/finance_settlement_preview_test.go)
- [engines/finance_statement_builder_test.go](../../engines/finance_statement_builder_test.go)
- [engines/finance_tax_test.go](../../engines/finance_tax_test.go)
- [engines/finance_year_end_close_test.go](../../engines/finance_year_end_close_test.go)
- [engines/flow_block_test.go](../../engines/flow_block_test.go)
- [engines/found_stage148_51_56_test.go](../../engines/found_stage148_51_56_test.go)
- [engines/free_text_line_test.go](../../engines/free_text_line_test.go)
- [engines/fuzz_test.go](../../engines/fuzz_test.go)
- [engines/gate_entry_test.go](../../engines/gate_entry_test.go)
- [engines/gift_return_stage148_45_test.go](../../engines/gift_return_stage148_45_test.go)
- [engines/gl_account_changes_test.go](../../engines/gl_account_changes_test.go)
- [engines/gl_attribution_test.go](../../engines/gl_attribution_test.go)
- [engines/gl_cost_center_test.go](../../engines/gl_cost_center_test.go)
- [engines/gl_source_line_test.go](../../engines/gl_source_line_test.go)
- [engines/golive_destinations_test.go](../../engines/golive_destinations_test.go)
- [engines/golive_import_totals_test.go](../../engines/golive_import_totals_test.go)
- [engines/golive_signoff_lock_test.go](../../engines/golive_signoff_lock_test.go)
- [engines/golive_test.go](../../engines/golive_test.go)
- [engines/goods_before_po_stage148_38_test.go](../../engines/goods_before_po_stage148_38_test.go)
- [engines/grn_inbox_stage148_49_test.go](../../engines/grn_inbox_stage148_49_test.go)
- [engines/grn_invoice_check_test.go](../../engines/grn_invoice_check_test.go)
- [engines/grn_location_test.go](../../engines/grn_location_test.go)
- [engines/grn_pricing_test.go](../../engines/grn_pricing_test.go)
- [engines/grn_rejected_notify_test.go](../../engines/grn_rejected_notify_test.go)
- [engines/grn_steps_quick_path_test.go](../../engines/grn_steps_quick_path_test.go)
- [engines/grn_steps_rejected_stock_test.go](../../engines/grn_steps_rejected_stock_test.go)
- [engines/grn_steps_test.go](../../engines/grn_steps_test.go)
- [engines/gst_companies_act_controls_posted_document_test.go](../../engines/gst_companies_act_controls_posted_document_test.go)
- [engines/gst_companies_act_controls_scale_test.go](../../engines/gst_companies_act_controls_scale_test.go)
- [engines/gst_inclusive_grn_test.go](../../engines/gst_inclusive_grn_test.go)
- [engines/gst_returns_files_test.go](../../engines/gst_returns_files_test.go)
- [engines/gst_test.go](../../engines/gst_test.go)
- [engines/gstr1_b2cl_test.go](../../engines/gstr1_b2cl_test.go)
- [engines/gstr1_lock_test.go](../../engines/gstr1_lock_test.go)
- [engines/guide_assistant_test.go](../../engines/guide_assistant_test.go)
- [engines/guide_enhancement_channel_pack_test.go](../../engines/guide_enhancement_channel_pack_test.go)
- [engines/guide_enhancement_till_close_test.go](../../engines/guide_enhancement_till_close_test.go)
- [engines/hr_attendance_day_test.go](../../engines/hr_attendance_day_test.go)
- [engines/hr_journeys_test.go](../../engines/hr_journeys_test.go)
- [engines/hr_new_joiner_test.go](../../engines/hr_new_joiner_test.go)
- [engines/hr_payroll_concurrency_test.go](../../engines/hr_payroll_concurrency_test.go)
- [engines/hr_payroll_export_scope_test.go](../../engines/hr_payroll_export_scope_test.go)
- [engines/hr_payroll_run_test.go](../../engines/hr_payroll_run_test.go)
- [engines/hr_payroll_test.go](../../engines/hr_payroll_test.go)
- [engines/hr_people_test.go](../../engines/hr_people_test.go)
- [engines/hr_tax_benefits_test.go](../../engines/hr_tax_benefits_test.go)
- [engines/hr_ui_step7_test.go](../../engines/hr_ui_step7_test.go)
- [engines/hsn_catalog_test.go](../../engines/hsn_catalog_test.go)
- [engines/hsn_suggest_test.go](../../engines/hsn_suggest_test.go)
- [engines/identity_access_review_test.go](../../engines/identity_access_review_test.go)
- [engines/identity_bootstrap_accounts_test.go](../../engines/identity_bootstrap_accounts_test.go)
- [engines/identity_leaver_test.go](../../engines/identity_leaver_test.go)
- [engines/identity_lifecycle_test.go](../../engines/identity_lifecycle_test.go)
- [engines/identity_sign_in_address_test.go](../../engines/identity_sign_in_address_test.go)
- [engines/image_drive_copy_test.go](../../engines/image_drive_copy_test.go)
- [engines/image_drive_test.go](../../engines/image_drive_test.go)
- [engines/import_column_match_test.go](../../engines/import_column_match_test.go)
- [engines/import_controls_test.go](../../engines/import_controls_test.go)
- [engines/import_crash_test.go](../../engines/import_crash_test.go)
- [engines/import_declared_totals_test.go](../../engines/import_declared_totals_test.go)
- [engines/import_dictionary_test.go](../../engines/import_dictionary_test.go)
- [engines/import_field_help_test.go](../../engines/import_field_help_test.go)
- [engines/import_file_retention_test.go](../../engines/import_file_retention_test.go)
- [engines/import_lineage_test.go](../../engines/import_lineage_test.go)
- [engines/import_load_order_test.go](../../engines/import_load_order_test.go)
- [engines/import_lookup_test.go](../../engines/import_lookup_test.go)
- [engines/import_master_invariant_test.go](../../engines/import_master_invariant_test.go)
- [engines/import_migration_history_test.go](../../engines/import_migration_history_test.go)
- [engines/import_migration_test.go](../../engines/import_migration_test.go)
- [engines/import_perf_test.go](../../engines/import_perf_test.go)
- [engines/import_rbac_test.go](../../engines/import_rbac_test.go)
- [engines/import_reconcile_bld032_test.go](../../engines/import_reconcile_bld032_test.go)
- [engines/import_resume_test.go](../../engines/import_resume_test.go)
- [engines/import_sanitize_test.go](../../engines/import_sanitize_test.go)
- [engines/import_staging_bulk_test.go](../../engines/import_staging_bulk_test.go)
- [engines/import_staging_test.go](../../engines/import_staging_test.go)
- [engines/import_update_merge_test.go](../../engines/import_update_merge_test.go)
- [engines/import_upload_resumable_test.go](../../engines/import_upload_resumable_test.go)
- [engines/inbound_test.go](../../engines/inbound_test.go)
- [engines/industry_lock_test.go](../../engines/industry_lock_test.go)
- [engines/input_canonical_test.go](../../engines/input_canonical_test.go)
- [engines/input_confusable_test.go](../../engines/input_confusable_test.go)
- [engines/insider_findings_test.go](../../engines/insider_findings_test.go)
- [engines/inspection_rules_stage148_33_test.go](../../engines/inspection_rules_stage148_33_test.go)
- [engines/integration_abuse_test.go](../../engines/integration_abuse_test.go)
- [engines/integration_freeze_test.go](../../engines/integration_freeze_test.go)
- [engines/integration_log_retention_test.go](../../engines/integration_log_retention_test.go)
- [engines/intercompany_test.go](../../engines/intercompany_test.go)
- [engines/inventory_adjustment_reversal_test.go](../../engines/inventory_adjustment_reversal_test.go)
- [engines/inventory_ats_batch_test.go](../../engines/inventory_ats_batch_test.go)
- [engines/inventory_intercompany_stock_test.go](../../engines/inventory_intercompany_stock_test.go)
- [engines/inventory_ledger_journey_test.go](../../engines/inventory_ledger_journey_test.go)
- [engines/inventory_ledger_snapshot_test.go](../../engines/inventory_ledger_snapshot_test.go)
- [engines/inventory_ledger_stock_location_test.go](../../engines/inventory_ledger_stock_location_test.go)
- [engines/inventory_mrp_change_batches_test.go](../../engines/inventory_mrp_change_batches_test.go)
- [engines/inventory_mrp_change_lines_test.go](../../engines/inventory_mrp_change_lines_test.go)
- [engines/inventory_rebalance_test.go](../../engines/inventory_rebalance_test.go)
- [engines/inventory_sales_velocity_test.go](../../engines/inventory_sales_velocity_test.go)
- [engines/inventory_stock_health_test.go](../../engines/inventory_stock_health_test.go)
- [engines/inventory_stock_location_split_test.go](../../engines/inventory_stock_location_split_test.go)
- [engines/inventory_stock_requests_test.go](../../engines/inventory_stock_requests_test.go)
- [engines/inventory_stock_view_test.go](../../engines/inventory_stock_view_test.go)
- [engines/inventory_store_filter_test.go](../../engines/inventory_store_filter_test.go)
- [engines/inventory_test.go](../../engines/inventory_test.go)
- [engines/inventory_transit_posting_test.go](../../engines/inventory_transit_posting_test.go)
- [engines/inventory_wms_step6_test.go](../../engines/inventory_wms_step6_test.go)
- [engines/invoice_due_date_test.go](../../engines/invoice_due_date_test.go)
- [engines/itc_bands_stage148_42_test.go](../../engines/itc_bands_stage148_42_test.go)
- [engines/item_alias_test.go](../../engines/item_alias_test.go)
- [engines/item_lookup_test.go](../../engines/item_lookup_test.go)
- [engines/item_master_test.go](../../engines/item_master_test.go)
- [engines/item_names_test.go](../../engines/item_names_test.go)
- [engines/item_policy_test.go](../../engines/item_policy_test.go)
- [engines/item_types_test.go](../../engines/item_types_test.go)
- [engines/job_boundary_test.go](../../engines/job_boundary_test.go)
- [engines/job_done_email_test.go](../../engines/job_done_email_test.go)
- [engines/job_handler_context_test.go](../../engines/job_handler_context_test.go)
- [engines/job_secret_redaction_test.go](../../engines/job_secret_redaction_test.go)
- [engines/job_work_statutory_test.go](../../engines/job_work_statutory_test.go)
- [engines/jobrunner_replica_claim_test.go](../../engines/jobrunner_replica_claim_test.go)
- [engines/jobrunner_test.go](../../engines/jobrunner_test.go)
- [engines/jobs_my_tasks_test.go](../../engines/jobs_my_tasks_test.go)
- [engines/journal_dimensions_test.go](../../engines/journal_dimensions_test.go)
- [engines/journal_templates_test.go](../../engines/journal_templates_test.go)
- [engines/journal_voucher_adversarial_test.go](../../engines/journal_voucher_adversarial_test.go)
- [engines/journal_voucher_paise_test.go](../../engines/journal_voucher_paise_test.go)
- [engines/journal_voucher_test.go](../../engines/journal_voucher_test.go)
- [engines/line_upload_test.go](../../engines/line_upload_test.go)
- [engines/locale_dates_test.go](../../engines/locale_dates_test.go)
- [engines/location_code_change_test.go](../../engines/location_code_change_test.go)
- [engines/location_cost_center_plan_test.go](../../engines/location_cost_center_plan_test.go)
- [engines/location_cost_center_test.go](../../engines/location_cost_center_test.go)
- [engines/location_identity_test.go](../../engines/location_identity_test.go)
- [engines/location_masters_test.go](../../engines/location_masters_test.go)
- [engines/location_new_store_test.go](../../engines/location_new_store_test.go)
- [engines/location_scope_test.go](../../engines/location_scope_test.go)
- [engines/logs_test.go](../../engines/logs_test.go)
- [engines/loyalty_admin_test.go](../../engines/loyalty_admin_test.go)
- [engines/loyalty_block_test.go](../../engines/loyalty_block_test.go)
- [engines/loyalty_bonus_test.go](../../engines/loyalty_bonus_test.go)
- [engines/loyalty_context_test.go](../../engines/loyalty_context_test.go)
- [engines/loyalty_occasion_test.go](../../engines/loyalty_occasion_test.go)
- [engines/loyalty_online_test.go](../../engines/loyalty_online_test.go)
- [engines/loyalty_otp_once_test.go](../../engines/loyalty_otp_once_test.go)
- [engines/loyalty_overview_test.go](../../engines/loyalty_overview_test.go)
- [engines/loyalty_redeem_point_worth_test.go](../../engines/loyalty_redeem_point_worth_test.go)
- [engines/loyalty_redeem_test.go](../../engines/loyalty_redeem_test.go)
- [engines/loyalty_redemption_deferral_test.go](../../engines/loyalty_redemption_deferral_test.go)
- [engines/loyalty_redemption_security_test.go](../../engines/loyalty_redemption_security_test.go)
- [engines/loyalty_scheme_test.go](../../engines/loyalty_scheme_test.go)
- [engines/loyalty_tier_rename_test.go](../../engines/loyalty_tier_rename_test.go)
- [engines/loyalty_tier_spend_test.go](../../engines/loyalty_tier_spend_test.go)
- [engines/loyalty_tier_test.go](../../engines/loyalty_tier_test.go)
- [engines/loyalty_tiering_test.go](../../engines/loyalty_tiering_test.go)
- [engines/loyalty_transfer_test.go](../../engines/loyalty_transfer_test.go)
- [engines/maintenance_cost_test.go](../../engines/maintenance_cost_test.go)
- [engines/manufacturing_bill_test.go](../../engines/manufacturing_bill_test.go)
- [engines/manufacturing_costing_test.go](../../engines/manufacturing_costing_test.go)
- [engines/manufacturing_material_plan_test.go](../../engines/manufacturing_material_plan_test.go)
- [engines/manufacturing_scheduling_test.go](../../engines/manufacturing_scheduling_test.go)
- [engines/manufacturing_scrap_lock_test.go](../../engines/manufacturing_scrap_lock_test.go)
- [engines/market_intelligence_test.go](../../engines/market_intelligence_test.go)
- [engines/master_data_validation_test.go](../../engines/master_data_validation_test.go)
- [engines/master_duplicates_test.go](../../engines/master_duplicates_test.go)
- [engines/master_merge_test.go](../../engines/master_merge_test.go)
- [engines/master_name_case_test.go](../../engines/master_name_case_test.go)
- [engines/master_recode_combination_test.go](../../engines/master_recode_combination_test.go)
- [engines/master_recode_test.go](../../engines/master_recode_test.go)
- [engines/material_issue_asset_test.go](../../engines/material_issue_asset_test.go)
- [engines/media_store_test.go](../../engines/media_store_test.go)
- [engines/memo_stock_gst_test.go](../../engines/memo_stock_gst_test.go)
- [engines/memo_stock_test.go](../../engines/memo_stock_test.go)
- [engines/mfa_otpauth_test.go](../../engines/mfa_otpauth_test.go)
- [engines/mfa_skew_test.go](../../engines/mfa_skew_test.go)
- [engines/mfa_tiers_privilege_test.go](../../engines/mfa_tiers_privilege_test.go)
- [engines/module_manifest_test.go](../../engines/module_manifest_test.go)
- [engines/modules_test.go](../../engines/modules_test.go)
- [engines/moving_cost_bills_test.go](../../engines/moving_cost_bills_test.go)
- [engines/moving_cost_bundle_return_test.go](../../engines/moving_cost_bundle_return_test.go)
- [engines/moving_cost_pieces_test.go](../../engines/moving_cost_pieces_test.go)
- [engines/moving_cost_test.go](../../engines/moving_cost_test.go)
- [engines/mrp_rules_test.go](../../engines/mrp_rules_test.go)
- [engines/network_down_47118_test.go](../../engines/network_down_47118_test.go)
- [engines/notification_clock_test.go](../../engines/notification_clock_test.go)
- [engines/notification_delivery_test.go](../../engines/notification_delivery_test.go)
- [engines/number_field_validation_test.go](../../engines/number_field_validation_test.go)
- [engines/number_series_country_test.go](../../engines/number_series_country_test.go)
- [engines/number_series_deleted_store_test.go](../../engines/number_series_deleted_store_test.go)
- [engines/number_series_record_code_test.go](../../engines/number_series_record_code_test.go)
- [engines/number_series_slash_test.go](../../engines/number_series_slash_test.go)
- [engines/number_series_test.go](../../engines/number_series_test.go)
- [engines/numbering_race_test.go](../../engines/numbering_race_test.go)
- [engines/oauth_client_credentials_test.go](../../engines/oauth_client_credentials_test.go)
- [engines/oms_backorder_test.go](../../engines/oms_backorder_test.go)
- [engines/oms_best_score_test.go](../../engines/oms_best_score_test.go)
- [engines/oms_bill_once_test.go](../../engines/oms_bill_once_test.go)
- [engines/oms_bill_shipping_stage148_46_test.go](../../engines/oms_bill_shipping_stage148_46_test.go)
- [engines/oms_channel_return_test.go](../../engines/oms_channel_return_test.go)
- [engines/oms_console_test.go](../../engines/oms_console_test.go)
- [engines/oms_convert_to_bill_test.go](../../engines/oms_convert_to_bill_test.go)
- [engines/oms_discount_types_test.go](../../engines/oms_discount_types_test.go)
- [engines/oms_document_numbers_test.go](../../engines/oms_document_numbers_test.go)
- [engines/oms_exception_queues_test.go](../../engines/oms_exception_queues_test.go)
- [engines/oms_freight_test.go](../../engines/oms_freight_test.go)
- [engines/oms_hop_test.go](../../engines/oms_hop_test.go)
- [engines/oms_order_lifecycle_test.go](../../engines/oms_order_lifecycle_test.go)
- [engines/oms_order_phone_test.go](../../engines/oms_order_phone_test.go)
- [engines/oms_payment_events_test.go](../../engines/oms_payment_events_test.go)
- [engines/oms_pick_without_barcode_test.go](../../engines/oms_pick_without_barcode_test.go)
- [engines/oms_process_test.go](../../engines/oms_process_test.go)
- [engines/oms_risk_hold_test.go](../../engines/oms_risk_hold_test.go)
- [engines/oms_store_hours_test.go](../../engines/oms_store_hours_test.go)
- [engines/oms_store_pickup_test.go](../../engines/oms_store_pickup_test.go)
- [engines/oms_substitution_test.go](../../engines/oms_substitution_test.go)
- [engines/oms_test.go](../../engines/oms_test.go)
- [engines/one_evidence_test.go](../../engines/one_evidence_test.go)
- [engines/ops_health_findings_test.go](../../engines/ops_health_findings_test.go)
- [engines/order_changes_test.go](../../engines/order_changes_test.go)
- [engines/order_dispatch_closure_test.go](../../engines/order_dispatch_closure_test.go)
- [engines/order_release_test.go](../../engines/order_release_test.go)
- [engines/order_ship_e2e_test.go](../../engines/order_ship_e2e_test.go)
- [engines/order_to_cash_reconciliation_bounds_test.go](../../engines/order_to_cash_reconciliation_bounds_test.go)
- [engines/order_to_cash_reconciliation_mismatches_test.go](../../engines/order_to_cash_reconciliation_mismatches_test.go)
- [engines/order_to_cash_reconciliation_outbox_test.go](../../engines/order_to_cash_reconciliation_outbox_test.go)
- [engines/order_to_cash_reconciliation_per_sku_test.go](../../engines/order_to_cash_reconciliation_per_sku_test.go)
- [engines/outbound_test.go](../../engines/outbound_test.go)
- [engines/outside_calls_test.go](../../engines/outside_calls_test.go)
- [engines/own_records_test.go](../../engines/own_records_test.go)
- [engines/owner_images_test.go](../../engines/owner_images_test.go)
- [engines/pack_units_stage148_35_test.go](../../engines/pack_units_stage148_35_test.go)
- [engines/package_reference_journeys_test.go](../../engines/package_reference_journeys_test.go)
- [engines/package_shipping_test.go](../../engines/package_shipping_test.go)
- [engines/packing_list_test.go](../../engines/packing_list_test.go)
- [engines/paise_test.go](../../engines/paise_test.go)
- [engines/parity_foundations_test.go](../../engines/parity_foundations_test.go)
- [engines/partial_settlement_test.go](../../engines/partial_settlement_test.go)
- [engines/password_policy_test.go](../../engines/password_policy_test.go)
- [engines/password_reset_redaction_test.go](../../engines/password_reset_redaction_test.go)
- [engines/password_reset_test.go](../../engines/password_reset_test.go)
- [engines/payment_file_test.go](../../engines/payment_file_test.go)
- [engines/payment_run_approval_test.go](../../engines/payment_run_approval_test.go)
- [engines/payroll_reconciliation_test.go](../../engines/payroll_reconciliation_test.go)
- [engines/period_close_bank_test.go](../../engines/period_close_bank_test.go)
- [engines/personal_data_minimisation_test.go](../../engines/personal_data_minimisation_test.go)
- [engines/personal_data_order_email_test.go](../../engines/personal_data_order_email_test.go)
- [engines/personal_data_register_test.go](../../engines/personal_data_register_test.go)
- [engines/phone_fuzz_test.go](../../engines/phone_fuzz_test.go)
- [engines/phone_test.go](../../engines/phone_test.go)
- [engines/piece_attribute_correction_stage148_40_test.go](../../engines/piece_attribute_correction_stage148_40_test.go)
- [engines/piece_codes_test.go](../../engines/piece_codes_test.go)
- [engines/piece_hold_stage148_41_test.go](../../engines/piece_hold_stage148_41_test.go)
- [engines/pim_ai_photo_attempts_test.go](../../engines/pim_ai_photo_attempts_test.go)
- [engines/pim_ai_photo_cutout_test.go](../../engines/pim_ai_photo_cutout_test.go)
- [engines/pim_ai_photos_test.go](../../engines/pim_ai_photos_test.go)
- [engines/pim_attribute_governance_test.go](../../engines/pim_attribute_governance_test.go)
- [engines/pim_attribute_types_test.go](../../engines/pim_attribute_types_test.go)
- [engines/pim_barcode_fuzz_test.go](../../engines/pim_barcode_fuzz_test.go)
- [engines/pim_barcode_grn_test.go](../../engines/pim_barcode_grn_test.go)
- [engines/pim_barcode_length_test.go](../../engines/pim_barcode_length_test.go)
- [engines/pim_barcode_test.go](../../engines/pim_barcode_test.go)
- [engines/pim_bulk_test.go](../../engines/pim_bulk_test.go)
- [engines/pim_category_rules_test.go](../../engines/pim_category_rules_test.go)
- [engines/pim_channel_template_test.go](../../engines/pim_channel_template_test.go)
- [engines/pim_content_assist_test.go](../../engines/pim_content_assist_test.go)
- [engines/pim_dam_test.go](../../engines/pim_dam_test.go)
- [engines/pim_declaration_packs_test.go](../../engines/pim_declaration_packs_test.go)
- [engines/pim_design_tags_test.go](../../engines/pim_design_tags_test.go)
- [engines/pim_design_values_test.go](../../engines/pim_design_values_test.go)
- [engines/pim_export_test.go](../../engines/pim_export_test.go)
- [engines/pim_family_readiness_test.go](../../engines/pim_family_readiness_test.go)
- [engines/pim_feed_test.go](../../engines/pim_feed_test.go)
- [engines/pim_group_conditions_test.go](../../engines/pim_group_conditions_test.go)
- [engines/pim_import_test.go](../../engines/pim_import_test.go)
- [engines/pim_item_lifecycle_test.go](../../engines/pim_item_lifecycle_test.go)
- [engines/pim_item_merge_test.go](../../engines/pim_item_merge_test.go)
- [engines/pim_markdown_aged_stock_test.go](../../engines/pim_markdown_aged_stock_test.go)
- [engines/pim_market_harvest_test.go](../../engines/pim_market_harvest_test.go)
- [engines/pim_media_exception_test.go](../../engines/pim_media_exception_test.go)
- [engines/pim_photo_lighten_test.go](../../engines/pim_photo_lighten_test.go)
- [engines/pim_products_test.go](../../engines/pim_products_test.go)
- [engines/pim_public_media_test.go](../../engines/pim_public_media_test.go)
- [engines/pim_publish_images_test.go](../../engines/pim_publish_images_test.go)
- [engines/pim_publish_revision_test.go](../../engines/pim_publish_revision_test.go)
- [engines/pim_publish_shopify_test.go](../../engines/pim_publish_shopify_test.go)
- [engines/pim_range_test.go](../../engines/pim_range_test.go)
- [engines/pim_related_test.go](../../engines/pim_related_test.go)
- [engines/pim_relations_test.go](../../engines/pim_relations_test.go)
- [engines/pim_reports_test.go](../../engines/pim_reports_test.go)
- [engines/pim_scheduled_item_changes_test.go](../../engines/pim_scheduled_item_changes_test.go)
- [engines/pim_slices_test.go](../../engines/pim_slices_test.go)
- [engines/pim_stewardship_market_test.go](../../engines/pim_stewardship_market_test.go)
- [engines/pim_stewardship_test.go](../../engines/pim_stewardship_test.go)
- [engines/pim_task_checklist_test.go](../../engines/pim_task_checklist_test.go)
- [engines/pim_tasks_test.go](../../engines/pim_tasks_test.go)
- [engines/pim_template_formula_test.go](../../engines/pim_template_formula_test.go)
- [engines/pim_transform_rules_test.go](../../engines/pim_transform_rules_test.go)
- [engines/pim_transform_steps_test.go](../../engines/pim_transform_steps_test.go)
- [engines/pim_transform_test.go](../../engines/pim_transform_test.go)
- [engines/pim_translation_test.go](../../engines/pim_translation_test.go)
- [engines/pim_value_rules_test.go](../../engines/pim_value_rules_test.go)
- [engines/pim_variant_code_test.go](../../engines/pim_variant_code_test.go)
- [engines/pim_workbench_bulk_test.go](../../engines/pim_workbench_bulk_test.go)
- [engines/planning_allocate_gap_test.go](../../engines/planning_allocate_gap_test.go)
- [engines/planning_forecast_test.go](../../engines/planning_forecast_test.go)
- [engines/planning_policy_simulator_test.go](../../engines/planning_policy_simulator_test.go)
- [engines/planning_run_test.go](../../engines/planning_run_test.go)
- [engines/planning_season_buy_test.go](../../engines/planning_season_buy_test.go)
- [engines/planning_test.go](../../engines/planning_test.go)
- [engines/platform_billing_test.go](../../engines/platform_billing_test.go)
- [engines/platform_console_test.go](../../engines/platform_console_test.go)
- [engines/platform_new_client_rehearsal_test.go](../../engines/platform_new_client_rehearsal_test.go)
- [engines/platform_server_load_test.go](../../engines/platform_server_load_test.go)
- [engines/platform_storage_test.go](../../engines/platform_storage_test.go)
- [engines/platform_system_faults_test.go](../../engines/platform_system_faults_test.go)
- [engines/po_approval_reminder_test.go](../../engines/po_approval_reminder_test.go)
- [engines/po_approval_rules_stage148_39_test.go](../../engines/po_approval_rules_stage148_39_test.go)
- [engines/po_attribute_columns_test.go](../../engines/po_attribute_columns_test.go)
- [engines/po_auto_cancel_test.go](../../engines/po_auto_cancel_test.go)
- [engines/po_design_agreement_test.go](../../engines/po_design_agreement_test.go)
- [engines/po_discounts_test.go](../../engines/po_discounts_test.go)
- [engines/po_line_control_test.go](../../engines/po_line_control_test.go)
- [engines/po_partial_receipt_test.go](../../engines/po_partial_receipt_test.go)
- [engines/po_receipt_policy_test.go](../../engines/po_receipt_policy_test.go)
- [engines/po_rule_roles_stage148_47_test.go](../../engines/po_rule_roles_stage148_47_test.go)
- [engines/po_stickers_test.go](../../engines/po_stickers_test.go)
- [engines/pos_allocation_test.go](../../engines/pos_allocation_test.go)
- [engines/pos_b2b_test.go](../../engines/pos_b2b_test.go)
- [engines/pos_below_cost_test.go](../../engines/pos_below_cost_test.go)
- [engines/pos_bill_cancel_test.go](../../engines/pos_bill_cancel_test.go)
- [engines/pos_bill_correct_test.go](../../engines/pos_bill_correct_test.go)
- [engines/pos_bill_correct_till_close_test.go](../../engines/pos_bill_correct_till_close_test.go)
- [engines/pos_bill_link_test.go](../../engines/pos_bill_link_test.go)
- [engines/pos_bill_number_test.go](../../engines/pos_bill_number_test.go)
- [engines/pos_bill_replace_test.go](../../engines/pos_bill_replace_test.go)
- [engines/pos_bought_together_test.go](../../engines/pos_bought_together_test.go)
- [engines/pos_customers_test.go](../../engines/pos_customers_test.go)
- [engines/pos_discount_types_test.go](../../engines/pos_discount_types_test.go)
- [engines/pos_lost_sales_test.go](../../engines/pos_lost_sales_test.go)
- [engines/pos_manual_discount_test.go](../../engines/pos_manual_discount_test.go)
- [engines/pos_offer_approval_test.go](../../engines/pos_offer_approval_test.go)
- [engines/pos_offer_combine_test.go](../../engines/pos_offer_combine_test.go)
- [engines/pos_offer_coupons_test.go](../../engines/pos_offer_coupons_test.go)
- [engines/pos_offer_funding_test.go](../../engines/pos_offer_funding_test.go)
- [engines/pos_offer_gifts_test.go](../../engines/pos_offer_gifts_test.go)
- [engines/pos_offer_item_slabs_test.go](../../engines/pos_offer_item_slabs_test.go)
- [engines/pos_offer_limits_test.go](../../engines/pos_offer_limits_test.go)
- [engines/pos_offer_lists_test.go](../../engines/pos_offer_lists_test.go)
- [engines/pos_offer_near_test.go](../../engines/pos_offer_near_test.go)
- [engines/pos_offer_payment_test.go](../../engines/pos_offer_payment_test.go)
- [engines/pos_offer_reports_test.go](../../engines/pos_offer_reports_test.go)
- [engines/pos_offer_tryout_test.go](../../engines/pos_offer_tryout_test.go)
- [engines/pos_offer_types_test.go](../../engines/pos_offer_types_test.go)
- [engines/pos_offers_test.go](../../engines/pos_offers_test.go)
- [engines/pos_offline_backdate_test.go](../../engines/pos_offline_backdate_test.go)
- [engines/pos_offline_sales_test.go](../../engines/pos_offline_sales_test.go)
- [engines/pos_return_correct_test.go](../../engines/pos_return_correct_test.go)
- [engines/pos_sales_change_test.go](../../engines/pos_sales_change_test.go)
- [engines/pos_sales_history_test.go](../../engines/pos_sales_history_test.go)
- [engines/pos_sellable_location_test.go](../../engines/pos_sellable_location_test.go)
- [engines/pos_session_auto_open_test.go](../../engines/pos_session_auto_open_test.go)
- [engines/pos_store_day_vs_usual_test.go](../../engines/pos_store_day_vs_usual_test.go)
- [engines/pos_tax_invoice_test.go](../../engines/pos_tax_invoice_test.go)
- [engines/pos_tender_concurrency_test.go](../../engines/pos_tender_concurrency_test.go)
- [engines/pos_tender_master_test.go](../../engines/pos_tender_master_test.go)
- [engines/pos_till_patterns_test.go](../../engines/pos_till_patterns_test.go)
- [engines/pos_till_series_test.go](../../engines/pos_till_series_test.go)
- [engines/pos_upi_qr_test.go](../../engines/pos_upi_qr_test.go)
- [engines/posted_stays_posted_test.go](../../engines/posted_stays_posted_test.go)
- [engines/posting_groups_returns_test.go](../../engines/posting_groups_returns_test.go)
- [engines/posting_groups_test.go](../../engines/posting_groups_test.go)
- [engines/posting_locks_grn_test.go](../../engines/posting_locks_grn_test.go)
- [engines/posting_locks_payslip_test.go](../../engines/posting_locks_payslip_test.go)
- [engines/posting_profiles_test.go](../../engines/posting_profiles_test.go)
- [engines/price_list_gst_test.go](../../engines/price_list_gst_test.go)
- [engines/print_agent_po_test.go](../../engines/print_agent_po_test.go)
- [engines/print_agent_receipt_invoice_test.go](../../engines/print_agent_receipt_invoice_test.go)
- [engines/print_agent_test.go](../../engines/print_agent_test.go)
- [engines/print_agent_version_test.go](../../engines/print_agent_version_test.go)
- [engines/print_export_test.go](../../engines/print_export_test.go)
- [engines/print_formats_test.go](../../engines/print_formats_test.go)
- [engines/print_generic_test.go](../../engines/print_generic_test.go)
- [engines/print_history_test.go](../../engines/print_history_test.go)
- [engines/print_log_business_day_test.go](../../engines/print_log_business_day_test.go)
- [engines/print_profiles_test.go](../../engines/print_profiles_test.go)
- [engines/print_sales_return_bld041_test.go](../../engines/print_sales_return_bld041_test.go)
- [engines/privacy_rights_run_test.go](../../engines/privacy_rights_run_test.go)
- [engines/privacy_rights_staff_vendor_test.go](../../engines/privacy_rights_staff_vendor_test.go)
- [engines/privacy_rights_sweep_test.go](../../engines/privacy_rights_sweep_test.go)
- [engines/privacy_rights_test.go](../../engines/privacy_rights_test.go)
- [engines/privilege_baseline_test.go](../../engines/privilege_baseline_test.go)
- [engines/privilege_change_test.go](../../engines/privilege_change_test.go)
- [engines/privileged_sessions_test.go](../../engines/privileged_sessions_test.go)
- [engines/procurement_approval_impact_test.go](../../engines/procurement_approval_impact_test.go)
- [engines/procurement_buying_type_test.go](../../engines/procurement_buying_type_test.go)
- [engines/procurement_company_charge_test.go](../../engines/procurement_company_charge_test.go)
- [engines/procurement_company_reports_test.go](../../engines/procurement_company_reports_test.go)
- [engines/procurement_company_use_series_test.go](../../engines/procurement_company_use_series_test.go)
- [engines/procurement_company_use_test.go](../../engines/procurement_company_use_test.go)
- [engines/procurement_day_limits_test.go](../../engines/procurement_day_limits_test.go)
- [engines/procurement_department_test.go](../../engines/procurement_department_test.go)
- [engines/procurement_last_rate_test.go](../../engines/procurement_last_rate_test.go)
- [engines/procurement_open_to_buy_test.go](../../engines/procurement_open_to_buy_test.go)
- [engines/procurement_po_mail_test.go](../../engines/procurement_po_mail_test.go)
- [engines/procurement_purchase_to_store_test.go](../../engines/procurement_purchase_to_store_test.go)
- [engines/procurement_purchase_to_store_waves_test.go](../../engines/procurement_purchase_to_store_waves_test.go)
- [engines/procurement_sold_before_due_test.go](../../engines/procurement_sold_before_due_test.go)
- [engines/procurement_test.go](../../engines/procurement_test.go)
- [engines/product_sheet_import_stage146_5_4_test.go](../../engines/product_sheet_import_stage146_5_4_test.go)
- [engines/production_bom_variance_test.go](../../engines/production_bom_variance_test.go)
- [engines/production_cost_test.go](../../engines/production_cost_test.go)
- [engines/project_test.go](../../engines/project_test.go)
- [engines/promise_date_test.go](../../engines/promise_date_test.go)
- [engines/provision_stock_locations_test.go](../../engines/provision_stock_locations_test.go)
- [engines/public_api_credentials_test.go](../../engines/public_api_credentials_test.go)
- [engines/public_api_replay_test.go](../../engines/public_api_replay_test.go)
- [engines/public_api_runtime_test.go](../../engines/public_api_runtime_test.go)
- [engines/purchase_contract_test.go](../../engines/purchase_contract_test.go)
- [engines/purchase_order_pricing_test.go](../../engines/purchase_order_pricing_test.go)
- [engines/purchase_order_test.go](../../engines/purchase_order_test.go)
- [engines/purchase_rate_test.go](../../engines/purchase_rate_test.go)
- [engines/purchase_requisition_catalog_test.go](../../engines/purchase_requisition_catalog_test.go)
- [engines/purchase_return_itc_test.go](../../engines/purchase_return_itc_test.go)
- [engines/purchase_return_test.go](../../engines/purchase_return_test.go)
- [engines/putaway_rules_test.go](../../engines/putaway_rules_test.go)
- [engines/putaway_split_test.go](../../engines/putaway_split_test.go)
- [engines/quality_aql_sampling_test.go](../../engines/quality_aql_sampling_test.go)
- [engines/quality_calibration_test.go](../../engines/quality_calibration_test.go)
- [engines/quality_inspection_test.go](../../engines/quality_inspection_test.go)
- [engines/quality_lot_genealogy_test.go](../../engines/quality_lot_genealogy_test.go)
- [engines/quality_maintenance_test.go](../../engines/quality_maintenance_test.go)
- [engines/quality_supplier_scar_test.go](../../engines/quality_supplier_scar_test.go)
- [engines/query_baseline_test.go](../../engines/query_baseline_test.go)
- [engines/query_explain_test.go](../../engines/query_explain_test.go)
- [engines/query_fingerprints_test.go](../../engines/query_fingerprints_test.go)
- [engines/quote_expiry_test.go](../../engines/quote_expiry_test.go)
- [engines/race_test.go](../../engines/race_test.go)
- [engines/reason_codes_governance_test.go](../../engines/reason_codes_governance_test.go)
- [engines/reason_codes_new_client_test.go](../../engines/reason_codes_new_client_test.go)
- [engines/reason_codes_test.go](../../engines/reason_codes_test.go)
- [engines/reason_severity_hold_test.go](../../engines/reason_severity_hold_test.go)
- [engines/receivables_ledger_reconciliation_test.go](../../engines/receivables_ledger_reconciliation_test.go)
- [engines/redteam_checkout_retry_test.go](../../engines/redteam_checkout_retry_test.go)
- [engines/redteam_owner_allocation_test.go](../../engines/redteam_owner_allocation_test.go)
- [engines/redteam_phone_field_test.go](../../engines/redteam_phone_field_test.go)
- [engines/redteam_return_replay_test.go](../../engines/redteam_return_replay_test.go)
- [engines/regions_codes_test.go](../../engines/regions_codes_test.go)
- [engines/release_versions_test.go](../../engines/release_versions_test.go)
- [engines/reorder_position_test.go](../../engines/reorder_position_test.go)
- [engines/repeated_corrections_test.go](../../engines/repeated_corrections_test.go)
- [engines/report_alerts_test.go](../../engines/report_alerts_test.go)
- [engines/report_ask_brain_test.go](../../engines/report_ask_brain_test.go)
- [engines/report_ask_client_ai_test.go](../../engines/report_ask_client_ai_test.go)
- [engines/report_ask_hints_test.go](../../engines/report_ask_hints_test.go)
- [engines/report_ask_reading_test.go](../../engines/report_ask_reading_test.go)
- [engines/report_ask_test.go](../../engines/report_ask_test.go)
- [engines/report_ask_words_test.go](../../engines/report_ask_words_test.go)
- [engines/report_barcode_current_test.go](../../engines/report_barcode_current_test.go)
- [engines/report_catalog_activity_test.go](../../engines/report_catalog_activity_test.go)
- [engines/report_catalog_gst_bridge_test.go](../../engines/report_catalog_gst_bridge_test.go)
- [engines/report_catalog_test.go](../../engines/report_catalog_test.go)
- [engines/report_catalog_transfer_gst_test.go](../../engines/report_catalog_transfer_gst_test.go)
- [engines/report_catalog_void_bills_test.go](../../engines/report_catalog_void_bills_test.go)
- [engines/report_catalog_wave_a_test.go](../../engines/report_catalog_wave_a_test.go)
- [engines/report_catalog_wave_b_test.go](../../engines/report_catalog_wave_b_test.go)
- [engines/report_catalog_wave_c_test.go](../../engines/report_catalog_wave_c_test.go)
- [engines/report_column_filters_test.go](../../engines/report_column_filters_test.go)
- [engines/report_company_item_name_test.go](../../engines/report_company_item_name_test.go)
- [engines/report_export_excel_test.go](../../engines/report_export_excel_test.go)
- [engines/report_export_freeze_test.go](../../engines/report_export_freeze_test.go)
- [engines/report_export_test.go](../../engines/report_export_test.go)
- [engines/report_hidden_data_test.go](../../engines/report_hidden_data_test.go)
- [engines/report_item_columns_test.go](../../engines/report_item_columns_test.go)
- [engines/report_numbers_test.go](../../engines/report_numbers_test.go)
- [engines/report_paging_any_report_test.go](../../engines/report_paging_any_report_test.go)
- [engines/report_paging_ledger_test.go](../../engines/report_paging_ledger_test.go)
- [engines/report_register_test.go](../../engines/report_register_test.go)
- [engines/report_registry_runs_test.go](../../engines/report_registry_runs_test.go)
- [engines/report_role_access_test.go](../../engines/report_role_access_test.go)
- [engines/report_row_types_test.go](../../engines/report_row_types_test.go)
- [engines/report_runs_test.go](../../engines/report_runs_test.go)
- [engines/report_sales_store_column_test.go](../../engines/report_sales_store_column_test.go)
- [engines/report_schedule_form_test.go](../../engines/report_schedule_form_test.go)
- [engines/report_schedules_test.go](../../engines/report_schedules_test.go)
- [engines/report_store_filter_reach_test.go](../../engines/report_store_filter_reach_test.go)
- [engines/report_store_scope_test.go](../../engines/report_store_scope_test.go)
- [engines/report_where_work_waits_test.go](../../engines/report_where_work_waits_test.go)
- [engines/reports_current_stock_test.go](../../engines/reports_current_stock_test.go)
- [engines/reports_operations_test.go](../../engines/reports_operations_test.go)
- [engines/request_lookups_test.go](../../engines/request_lookups_test.go)
- [engines/requisition_lines_test.go](../../engines/requisition_lines_test.go)
- [engines/reservation_release_test.go](../../engines/reservation_release_test.go)
- [engines/reservation_sweeper_test.go](../../engines/reservation_sweeper_test.go)
- [engines/reserved_stock_test.go](../../engines/reserved_stock_test.go)
- [engines/resource_exhaustion_disk_test.go](../../engines/resource_exhaustion_disk_test.go)
- [engines/retry_storm_49105_test.go](../../engines/retry_storm_49105_test.go)
- [engines/return_dispositions_test.go](../../engines/return_dispositions_test.go)
- [engines/return_routing_test.go](../../engines/return_routing_test.go)
- [engines/return_store_channel_test.go](../../engines/return_store_channel_test.go)
- [engines/returns_centralised_test.go](../../engines/returns_centralised_test.go)
- [engines/returns_ledger_backfill_test.go](../../engines/returns_ledger_backfill_test.go)
- [engines/returns_reverse_pickup_test.go](../../engines/returns_reverse_pickup_test.go)
- [engines/returns_store_scope_test.go](../../engines/returns_store_scope_test.go)
- [engines/reversible_terminal_status_test.go](../../engines/reversible_terminal_status_test.go)
- [engines/review_fixes_test.go](../../engines/review_fixes_test.go)
- [engines/rfq_sourcing_test.go](../../engines/rfq_sourcing_test.go)
- [engines/role_access_test.go](../../engines/role_access_test.go)
- [engines/role_landing_test.go](../../engines/role_landing_test.go)
- [engines/role_templates_test.go](../../engines/role_templates_test.go)
- [engines/rounding_test.go](../../engines/rounding_test.go)
- [engines/runaway_number_limits_test.go](../../engines/runaway_number_limits_test.go)
- [engines/s3_sigv4_test.go](../../engines/s3_sigv4_test.go)
- [engines/saas_invoice_gst_test.go](../../engines/saas_invoice_gst_test.go)
- [engines/saas_subscription_test.go](../../engines/saas_subscription_test.go)
- [engines/saas_test.go](../../engines/saas_test.go)
- [engines/safe_overrides_test.go](../../engines/safe_overrides_test.go)
- [engines/sale_edit_history_test.go](../../engines/sale_edit_history_test.go)
- [engines/sales_incentives_test.go](../../engines/sales_incentives_test.go)
- [engines/sandbox_rehearsal_test.go](../../engines/sandbox_rehearsal_test.go)
- [engines/sandbox_side_effects_test.go](../../engines/sandbox_side_effects_test.go)
- [engines/sandbox_test.go](../../engines/sandbox_test.go)
- [engines/schedule_claim_test.go](../../engines/schedule_claim_test.go)
- [engines/scheduler_leader_test.go](../../engines/scheduler_leader_test.go)
- [engines/scope_policy_test.go](../../engines/scope_policy_test.go)
- [engines/second_person_test.go](../../engines/second_person_test.go)
- [engines/secret_keyring_test.go](../../engines/secret_keyring_test.go)
- [engines/security_baseline_test.go](../../engines/security_baseline_test.go)
- [engines/security_cost_guard_test.go](../../engines/security_cost_guard_test.go)
- [engines/security_cost_test.go](../../engines/security_cost_test.go)
- [engines/security_detection_abuse_test.go](../../engines/security_detection_abuse_test.go)
- [engines/security_detection_tuning_test.go](../../engines/security_detection_tuning_test.go)
- [engines/security_events_test.go](../../engines/security_events_test.go)
- [engines/security_evidence_encryption_test.go](../../engines/security_evidence_encryption_test.go)
- [engines/security_export_backfill_test.go](../../engines/security_export_backfill_test.go)
- [engines/security_export_test.go](../../engines/security_export_test.go)
- [engines/security_key_folder_test.go](../../engines/security_key_folder_test.go)
- [engines/security_log_retention_test.go](../../engines/security_log_retention_test.go)
- [engines/security_posture_verify_test.go](../../engines/security_posture_verify_test.go)
- [engines/security_rest_test.go](../../engines/security_rest_test.go)
- [engines/security_sign_in_friction_test.go](../../engines/security_sign_in_friction_test.go)
- [engines/security_test.go](../../engines/security_test.go)
- [engines/security_test_alert_test.go](../../engines/security_test_alert_test.go)
- [engines/sensitive_fields_digest_test.go](../../engines/sensitive_fields_digest_test.go)
- [engines/sensitive_fields_test.go](../../engines/sensitive_fields_test.go)
- [engines/serial_issue_gate_test.go](../../engines/serial_issue_gate_test.go)
- [engines/service_desk_history_test.go](../../engines/service_desk_history_test.go)
- [engines/service_desk_test.go](../../engines/service_desk_test.go)
- [engines/service_entry_test.go](../../engines/service_entry_test.go)
- [engines/service_field_visit_test.go](../../engines/service_field_visit_test.go)
- [engines/service_knowledge_base_test.go](../../engines/service_knowledge_base_test.go)
- [engines/service_management_test.go](../../engines/service_management_test.go)
- [engines/service_ticket_close_once_test.go](../../engines/service_ticket_close_once_test.go)
- [engines/service_ticket_series_test.go](../../engines/service_ticket_series_test.go)
- [engines/setoff_test.go](../../engines/setoff_test.go)
- [engines/settings_registry_test.go](../../engines/settings_registry_test.go)
- [engines/settlement_reconcile_test.go](../../engines/settlement_reconcile_test.go)
- [engines/setup_einvoice_turnover_counts_test.go](../../engines/setup_einvoice_turnover_counts_test.go)
- [engines/setup_einvoice_turnover_warning_test.go](../../engines/setup_einvoice_turnover_warning_test.go)
- [engines/setup_finance_cache_test.go](../../engines/setup_finance_cache_test.go)
- [engines/setup_guide_test.go](../../engines/setup_guide_test.go)
- [engines/setup_operator_test.go](../../engines/setup_operator_test.go)
- [engines/setup_path_test.go](../../engines/setup_path_test.go)
- [engines/setup_readiness_test.go](../../engines/setup_readiness_test.go)
- [engines/setup_step_history_test.go](../../engines/setup_step_history_test.go)
- [engines/setup_try_test.go](../../engines/setup_try_test.go)
- [engines/shipping_package_split_handover_test.go](../../engines/shipping_package_split_handover_test.go)
- [engines/shipping_package_test.go](../../engines/shipping_package_test.go)
- [engines/shopify_crm_push_test.go](../../engines/shopify_crm_push_test.go)
- [engines/shopify_locations_test.go](../../engines/shopify_locations_test.go)
- [engines/shopify_modules_test.go](../../engines/shopify_modules_test.go)
- [engines/shopify_order_move_test.go](../../engines/shopify_order_move_test.go)
- [engines/shopify_order_visit_test.go](../../engines/shopify_order_visit_test.go)
- [engines/shopify_pim_content_test.go](../../engines/shopify_pim_content_test.go)
- [engines/shopify_price_job_test.go](../../engines/shopify_price_job_test.go)
- [engines/shopify_relations_test.go](../../engines/shopify_relations_test.go)
- [engines/shopify_stock_layout_test.go](../../engines/shopify_stock_layout_test.go)
- [engines/shopify_sync_test.go](../../engines/shopify_sync_test.go)
- [engines/short_pick_hold_test.go](../../engines/short_pick_hold_test.go)
- [engines/sourcing_limits_test.go](../../engines/sourcing_limits_test.go)
- [engines/state_forecast_test.go](../../engines/state_forecast_test.go)
- [engines/status_transition_approval_setoff_stewardship_import_test.go](../../engines/status_transition_approval_setoff_stewardship_import_test.go)
- [engines/status_transition_approval_wms_service_test.go](../../engines/status_transition_approval_wms_service_test.go)
- [engines/status_transition_fifth_is_strict_test.go](../../engines/status_transition_fifth_is_strict_test.go)
- [engines/status_transition_fourth_is_strict_test.go](../../engines/status_transition_fourth_is_strict_test.go)
- [engines/status_transition_map_test.go](../../engines/status_transition_map_test.go)
- [engines/status_transition_money_stock_doctypes_test.go](../../engines/status_transition_money_stock_doctypes_test.go)
- [engines/status_transition_posting_doctypes_test.go](../../engines/status_transition_posting_doctypes_test.go)
- [engines/status_transition_seventh_is_strict_test.go](../../engines/status_transition_seventh_is_strict_test.go)
- [engines/status_transition_sixth_is_strict_test.go](../../engines/status_transition_sixth_is_strict_test.go)
- [engines/status_transition_third_is_strict_test.go](../../engines/status_transition_third_is_strict_test.go)
- [engines/step_bill_pays_test.go](../../engines/step_bill_pays_test.go)
- [engines/sticker_document_source_test.go](../../engines/sticker_document_source_test.go)
- [engines/sticker_print_retry_test.go](../../engines/sticker_print_retry_test.go)
- [engines/sticker_print_runs_test.go](../../engines/sticker_print_runs_test.go)
- [engines/sticker_printer_preset_test.go](../../engines/sticker_printer_preset_test.go)
- [engines/sticker_test.go](../../engines/sticker_test.go)
- [engines/stickers_test.go](../../engines/stickers_test.go)
- [engines/stock_age_inspection_test.go](../../engines/stock_age_inspection_test.go)
- [engines/stock_age_scope_test.go](../../engines/stock_age_scope_test.go)
- [engines/stock_controls_556_test.go](../../engines/stock_controls_556_test.go)
- [engines/stock_defaults_test.go](../../engines/stock_defaults_test.go)
- [engines/stock_from_to_test.go](../../engines/stock_from_to_test.go)
- [engines/stock_integrity_test.go](../../engines/stock_integrity_test.go)
- [engines/stock_ledger_idempotency_test.go](../../engines/stock_ledger_idempotency_test.go)
- [engines/stock_location_physical_test.go](../../engines/stock_location_physical_test.go)
- [engines/stock_locations_doc_lines_test.go](../../engines/stock_locations_doc_lines_test.go)
- [engines/stock_locations_test.go](../../engines/stock_locations_test.go)
- [engines/storage_forecast_doc_test.go](../../engines/storage_forecast_doc_test.go)
- [engines/storage_safety_test.go](../../engines/storage_safety_test.go)
- [engines/store_access_test.go](../../engines/store_access_test.go)
- [engines/store_app_phone_pin_test.go](../../engines/store_app_phone_pin_test.go)
- [engines/store_app_test.go](../../engines/store_app_test.go)
- [engines/store_manager_grn_test.go](../../engines/store_manager_grn_test.go)
- [engines/store_view_test.go](../../engines/store_view_test.go)
- [engines/stored_value_breakage_test.go](../../engines/stored_value_breakage_test.go)
- [engines/stored_value_reset_test.go](../../engines/stored_value_reset_test.go)
- [engines/stored_value_test.go](../../engines/stored_value_test.go)
- [engines/supplier_portal_orders_test.go](../../engines/supplier_portal_orders_test.go)
- [engines/supply_proposals_one_po_test.go](../../engines/supply_proposals_one_po_test.go)
- [engines/supply_proposals_test.go](../../engines/supply_proposals_test.go)
- [engines/supply_state_po_store_test.go](../../engines/supply_state_po_store_test.go)
- [engines/supply_state_vendor_required_test.go](../../engines/supply_state_vendor_required_test.go)
- [engines/synthetic_tenant_bulk_test.go](../../engines/synthetic_tenant_bulk_test.go)
- [engines/synthetic_tenant_flows_test.go](../../engines/synthetic_tenant_flows_test.go)
- [engines/synthetic_tenant_test.go](../../engines/synthetic_tenant_test.go)
- [engines/system_faults_test.go](../../engines/system_faults_test.go)
- [engines/task_inbox_batch_test.go](../../engines/task_inbox_batch_test.go)
- [engines/task_inbox_test.go](../../engines/task_inbox_test.go)
- [engines/task_inbox_today_test.go](../../engines/task_inbox_today_test.go)
- [engines/task_runs_test.go](../../engines/task_runs_test.go)
- [engines/tax_document_numbers_test.go](../../engines/tax_document_numbers_test.go)
- [engines/tds_vendor_returns_test.go](../../engines/tds_vendor_returns_test.go)
- [engines/telemetry_redaction_test.go](../../engines/telemetry_redaction_test.go)
- [engines/tenant_background_test.go](../../engines/tenant_background_test.go)
- [engines/tenant_lifecycle_test.go](../../engines/tenant_lifecycle_test.go)
- [engines/tenant_lifecycle_walk_test.go](../../engines/tenant_lifecycle_walk_test.go)
- [engines/tenant_limits_test.go](../../engines/tenant_limits_test.go)
- [engines/tenant_masked_copy_test.go](../../engines/tenant_masked_copy_test.go)
- [engines/tenant_portable_export_test.go](../../engines/tenant_portable_export_test.go)
- [engines/tenant_removal_atomic_test.go](../../engines/tenant_removal_atomic_test.go)
- [engines/tenant_reset_test.go](../../engines/tenant_reset_test.go)
- [engines/tenant_trial_test.go](../../engines/tenant_trial_test.go)
- [engines/tenant_workers_bld028_test.go](../../engines/tenant_workers_bld028_test.go)
- [engines/testdata/unnamed-document-updates.txt](../../engines/testdata/unnamed-document-updates.txt)
- [engines/testdb_test.go](../../engines/testdb_test.go)
- [engines/text_cut_test.go](../../engines/text_cut_test.go)
- [engines/till_cash_test.go](../../engines/till_cash_test.go)
- [engines/traceability_test.go](../../engines/traceability_test.go)
- [engines/transaction_controls_test.go](../../engines/transaction_controls_test.go)
- [engines/transfer_allocation_test.go](../../engines/transfer_allocation_test.go)
- [engines/transfer_bins_test.go](../../engines/transfer_bins_test.go)
- [engines/transfer_fill_policy_test.go](../../engines/transfer_fill_policy_test.go)
- [engines/transfer_lifecycle_test.go](../../engines/transfer_lifecycle_test.go)
- [engines/transfer_orders_test.go](../../engines/transfer_orders_test.go)
- [engines/transfer_reason_required_test.go](../../engines/transfer_reason_required_test.go)
- [engines/transfer_reserve_test.go](../../engines/transfer_reserve_test.go)
- [engines/transfer_store_scope_test.go](../../engines/transfer_store_scope_test.go)
- [engines/transfer_waves_test.go](../../engines/transfer_waves_test.go)
- [engines/trial_balance_as_of_test.go](../../engines/trial_balance_as_of_test.go)
- [engines/txn_state_test.go](../../engines/txn_state_test.go)
- [engines/uat_brd_cases_doc_test.go](../../engines/uat_brd_cases_doc_test.go)
- [engines/unicommerce_text_test.go](../../engines/unicommerce_text_test.go)
- [engines/uom_test.go](../../engines/uom_test.go)
- [engines/upload_test.go](../../engines/upload_test.go)
- [engines/usability_test.go](../../engines/usability_test.go)
- [engines/ux_test.go](../../engines/ux_test.go)
- [engines/vendor_advance_stage148_50_test.go](../../engines/vendor_advance_stage148_50_test.go)
- [engines/vendor_advance_test.go](../../engines/vendor_advance_test.go)
- [engines/vendor_agreement_alert_test.go](../../engines/vendor_agreement_alert_test.go)
- [engines/vendor_bill_group_test.go](../../engines/vendor_bill_group_test.go)
- [engines/vendor_change_test.go](../../engines/vendor_change_test.go)
- [engines/vendor_invoice_before_po_test.go](../../engines/vendor_invoice_before_po_test.go)
- [engines/vendor_invoice_test.go](../../engines/vendor_invoice_test.go)
- [engines/vendor_master_test.go](../../engines/vendor_master_test.go)
- [engines/vendor_onboarding_test.go](../../engines/vendor_onboarding_test.go)
- [engines/vendor_po_link_test.go](../../engines/vendor_po_link_test.go)
- [engines/vendor_price_agreement_test.go](../../engines/vendor_price_agreement_test.go)
- [engines/vendor_rebate_test.go](../../engines/vendor_rebate_test.go)
- [engines/vendor_scorecard_test.go](../../engines/vendor_scorecard_test.go)
- [engines/voucher_rules_test.go](../../engines/voucher_rules_test.go)
- [engines/voucher_test.go](../../engines/voucher_test.go)
- [engines/warehouse_task_test.go](../../engines/warehouse_task_test.go)
- [engines/warehouse_work_queue_test.go](../../engines/warehouse_work_queue_test.go)
- [engines/web_push_test.go](../../engines/web_push_test.go)
- [engines/webauthn_test.go](../../engines/webauthn_test.go)
- [engines/webhook_test.go](../../engines/webhook_test.go)
- [engines/wholesale_fixture_stage148_31_test.go](../../engines/wholesale_fixture_stage148_31_test.go)
- [engines/wholesale_stage148_31_fix_test.go](../../engines/wholesale_stage148_31_fix_test.go)
- [engines/wholesale_stage148_31_test.go](../../engines/wholesale_stage148_31_test.go)
- [engines/wms_appointment_scheduling_test.go](../../engines/wms_appointment_scheduling_test.go)
- [engines/wms_bin_allocation_test.go](../../engines/wms_bin_allocation_test.go)
- [engines/wms_bin_move_test.go](../../engines/wms_bin_move_test.go)
- [engines/wms_bin_rules_test.go](../../engines/wms_bin_rules_test.go)
- [engines/wms_count_sheet_test.go](../../engines/wms_count_sheet_test.go)
- [engines/wms_cycle_count_skip_test.go](../../engines/wms_cycle_count_skip_test.go)
- [engines/wms_enterprise_test.go](../../engines/wms_enterprise_test.go)
- [engines/wms_gaps_test.go](../../engines/wms_gaps_test.go)
- [engines/wms_inbound_work_test.go](../../engines/wms_inbound_work_test.go)
- [engines/wms_inventory_control_depth_test.go](../../engines/wms_inventory_control_depth_test.go)
- [engines/wms_labour_billing_depth_test.go](../../engines/wms_labour_billing_depth_test.go)
- [engines/wms_loading_complete_once_test.go](../../engines/wms_loading_complete_once_test.go)
- [engines/wms_outbound_work_test.go](../../engines/wms_outbound_work_test.go)
- [engines/wms_owner_isolation_test.go](../../engines/wms_owner_isolation_test.go)
- [engines/wms_p2_test.go](../../engines/wms_p2_test.go)
- [engines/wms_putaway_all_test.go](../../engines/wms_putaway_all_test.go)
- [engines/wms_single_owner_test.go](../../engines/wms_single_owner_test.go)
- [engines/wms_slotting_capacity_test.go](../../engines/wms_slotting_capacity_test.go)
- [engines/wms_storage_snapshot_test.go](../../engines/wms_storage_snapshot_test.go)
- [engines/wms_store_scope_test.go](../../engines/wms_store_scope_test.go)
- [engines/wms_task_spine_p2_test.go](../../engines/wms_task_spine_p2_test.go)
- [engines/wms_vas_test.go](../../engines/wms_vas_test.go)
- [engines/wms_wave_assign_atomic_test.go](../../engines/wms_wave_assign_atomic_test.go)
- [engines/wms_wave_lifecycle_transitions_test.go](../../engines/wms_wave_lifecycle_transitions_test.go)
- [engines/work_queue_emitters_left_test.go](../../engines/work_queue_emitters_left_test.go)
- [engines/worker_inventory_bld044_test.go](../../engines/worker_inventory_bld044_test.go)
- [engines/worker_sweep_test.go](../../engines/worker_sweep_test.go)
- [engines/workflow_send_test.go](../../engines/workflow_send_test.go)
- [engines/workflow_test.go](../../engines/workflow_test.go)
- [engines/xlsx_reader_test.go](../../engines/xlsx_reader_test.go)
- [internal/docgen/files_test.go](../../internal/docgen/files_test.go)
- [internal/formula/formula_test.go](../../internal/formula/formula_test.go)
- [internal/kb/accessibility_test.go](../../internal/kb/accessibility_test.go)
- [internal/kb/build_test.go](../../internal/kb/build_test.go)
- [internal/kb/catalog_extensions_test.go](../../internal/kb/catalog_extensions_test.go)
- [internal/kb/content_headings_test.go](../../internal/kb/content_headings_test.go)
- [internal/kb/drift_test.go](../../internal/kb/drift_test.go)
- [internal/kb/easy_guide_test.go](../../internal/kb/easy_guide_test.go)
- [internal/kb/guide_parity_test.go](../../internal/kb/guide_parity_test.go)
- [internal/kb/lessons_test.go](../../internal/kb/lessons_test.go)
- [internal/kb/links_test.go](../../internal/kb/links_test.go)
- [internal/kb/manual_images_test.go](../../internal/kb/manual_images_test.go)
- [internal/kb/manuals_test.go](../../internal/kb/manuals_test.go)
- [internal/kb/markdown_test.go](../../internal/kb/markdown_test.go)
- [internal/pdftext/pdf_writer_test.go](../../internal/pdftext/pdf_writer_test.go)
- [internal/releasegate/gate_schedule_test.go](../../internal/releasegate/gate_schedule_test.go)
- [internal/releasegate/gate_test.go](../../internal/releasegate/gate_test.go)
- [internal/releasegate/restore_drill_script_test.go](../../internal/releasegate/restore_drill_script_test.go)
- [internal/repolayout/headers_test.go](../../internal/repolayout/headers_test.go)
- [internal/repolayout/layout_test.go](../../internal/repolayout/layout_test.go)
- [internal/repolayout/row_reads_test.go](../../internal/repolayout/row_reads_test.go)
- [internal/repolayout/text_cut_test.go](../../internal/repolayout/text_cut_test.go)
- [internal/securityscan/bypass_test.go](../../internal/securityscan/bypass_test.go)
- [internal/securityscan/compliance_matrix_test.go](../../internal/securityscan/compliance_matrix_test.go)
- [internal/securityscan/egress_test.go](../../internal/securityscan/egress_test.go)
- [internal/securityscan/rows_err_test.go](../../internal/securityscan/rows_err_test.go)
- [internal/securityscan/secrets_history_test.go](../../internal/securityscan/secrets_history_test.go)
- [internal/securityscan/secrets_test.go](../../internal/securityscan/secrets_test.go)
- [internal/securityscan/sql_splice_test.go](../../internal/securityscan/sql_splice_test.go)
- [internal/securityscan/surface_test.go](../../internal/securityscan/surface_test.go)
- [internal/server/action_only_status_test.go](../../internal/server/action_only_status_test.go)
- [internal/server/admin_password_reset_test.go](../../internal/server/admin_password_reset_test.go)
- [internal/server/admission_test.go](../../internal/server/admission_test.go)
- [internal/server/admission_till_write_test.go](../../internal/server/admission_till_write_test.go)
- [internal/server/adversarial_replay_test.go](../../internal/server/adversarial_replay_test.go)
- [internal/server/ai_access_fixa_test.go](../../internal/server/ai_access_fixa_test.go)
- [internal/server/ai_access_stage148_37_test.go](../../internal/server/ai_access_stage148_37_test.go)
- [internal/server/api_access_contract_test.go](../../internal/server/api_access_contract_test.go)
- [internal/server/api_access_e2e_test.go](../../internal/server/api_access_e2e_test.go)
- [internal/server/api_access_test.go](../../internal/server/api_access_test.go)
- [internal/server/api_access_wave2_test.go](../../internal/server/api_access_wave2_test.go)
- [internal/server/apierror_test.go](../../internal/server/apierror_test.go)
- [internal/server/approval_log_scope_test.go](../../internal/server/approval_log_scope_test.go)
- [internal/server/approval_log_stage148_44_test.go](../../internal/server/approval_log_stage148_44_test.go)
- [internal/server/atomicity_injection_checkout_test.go](../../internal/server/atomicity_injection_checkout_test.go)
- [internal/server/attachment_disposition_test.go](../../internal/server/attachment_disposition_test.go)
- [internal/server/attachments_test.go](../../internal/server/attachments_test.go)
- [internal/server/auth_logout_test.go](../../internal/server/auth_logout_test.go)
- [internal/server/auth_test.go](../../internal/server/auth_test.go)
- [internal/server/authorization_contract_doc_test.go](../../internal/server/authorization_contract_doc_test.go)
- [internal/server/authorization_contract_test.go](../../internal/server/authorization_contract_test.go)
- [internal/server/backup_failure_test.go](../../internal/server/backup_failure_test.go)
- [internal/server/bin_generator_test.go](../../internal/server/bin_generator_test.go)
- [internal/server/bld020_boundary_matrix_test.go](../../internal/server/bld020_boundary_matrix_test.go)
- [internal/server/bld029_noisy_neighbor_test.go](../../internal/server/bld029_noisy_neighbor_test.go)
- [internal/server/bld031_shopify_webhook_contract_test.go](../../internal/server/bld031_shopify_webhook_contract_test.go)
- [internal/server/bld033_home_recent_sort_test.go](../../internal/server/bld033_home_recent_sort_test.go)
- [internal/server/break_probe_test.go](../../internal/server/break_probe_test.go)
- [internal/server/bulk_purchase_bills_test.go](../../internal/server/bulk_purchase_bills_test.go)
- [internal/server/bulk_purchase_send_test.go](../../internal/server/bulk_purchase_send_test.go)
- [internal/server/bulk_purchase_test.go](../../internal/server/bulk_purchase_test.go)
- [internal/server/bulk_sales_test.go](../../internal/server/bulk_sales_test.go)
- [internal/server/channel_files_test.go](../../internal/server/channel_files_test.go)
- [internal/server/channel_listings_test.go](../../internal/server/channel_listings_test.go)
- [internal/server/charge_entries_test.go](../../internal/server/charge_entries_test.go)
- [internal/server/checkout_retry_test.go](../../internal/server/checkout_retry_test.go)
- [internal/server/client_ip_test.go](../../internal/server/client_ip_test.go)
- [internal/server/client_weight_test.go](../../internal/server/client_weight_test.go)
- [internal/server/command_keys_recovery_test.go](../../internal/server/command_keys_recovery_test.go)
- [internal/server/command_keys_test.go](../../internal/server/command_keys_test.go)
- [internal/server/connector_credentials_screen_4985c_test.go](../../internal/server/connector_credentials_screen_4985c_test.go)
- [internal/server/content_boundary_test.go](../../internal/server/content_boundary_test.go)
- [internal/server/control_panel_operator_only_test.go](../../internal/server/control_panel_operator_only_test.go)
- [internal/server/control_panel_pause_resume_test.go](../../internal/server/control_panel_pause_resume_test.go)
- [internal/server/cors_boundary_test.go](../../internal/server/cors_boundary_test.go)
- [internal/server/courier_netdown_47118_test.go](../../internal/server/courier_netdown_47118_test.go)
- [internal/server/courier_resolve_47118a_test.go](../../internal/server/courier_resolve_47118a_test.go)
- [internal/server/courier_screen_47118bs_test.go](../../internal/server/courier_screen_47118bs_test.go)
- [internal/server/create_store_scope_test.go](../../internal/server/create_store_scope_test.go)
- [internal/server/credentials_test.go](../../internal/server/credentials_test.go)
- [internal/server/credit_note_nothing_test.go](../../internal/server/credit_note_nothing_test.go)
- [internal/server/custom_orders_stage148_36_test.go](../../internal/server/custom_orders_stage148_36_test.go)
- [internal/server/dast_test.go](../../internal/server/dast_test.go)
- [internal/server/dast_workflow_abuse_test.go](../../internal/server/dast_workflow_abuse_test.go)
- [internal/server/date_display_test.go](../../internal/server/date_display_test.go)
- [internal/server/date_order_test.go](../../internal/server/date_order_test.go)
- [internal/server/deactivated_user_test.go](../../internal/server/deactivated_user_test.go)
- [internal/server/disclosure_test.go](../../internal/server/disclosure_test.go)
- [internal/server/doc_engine_version_test.go](../../internal/server/doc_engine_version_test.go)
- [internal/server/doc_find_test.go](../../internal/server/doc_find_test.go)
- [internal/server/doc_own_screen_test.go](../../internal/server/doc_own_screen_test.go)
- [internal/server/doc_unsupported_method_test.go](../../internal/server/doc_unsupported_method_test.go)
- [internal/server/doc_upsert_guard_test.go](../../internal/server/doc_upsert_guard_test.go)
- [internal/server/document_numbering_api_test.go](../../internal/server/document_numbering_api_test.go)
- [internal/server/document_read_rule_test.go](../../internal/server/document_read_rule_test.go)
- [internal/server/duplicate_key_test.go](../../internal/server/duplicate_key_test.go)
- [internal/server/employee_own_records_test.go](../../internal/server/employee_own_records_test.go)
- [internal/server/error_catalog_coverage_test.go](../../internal/server/error_catalog_coverage_test.go)
- [internal/server/error_catalog_extensions_test.go](../../internal/server/error_catalog_extensions_test.go)
- [internal/server/error_wording_test.go](../../internal/server/error_wording_test.go)
- [internal/server/events_test.go](../../internal/server/events_test.go)
- [internal/server/expense_bill_test.go](../../internal/server/expense_bill_test.go)
- [internal/server/expenses_employee_access_test.go](../../internal/server/expenses_employee_access_test.go)
- [internal/server/finance_dry_run_test.go](../../internal/server/finance_dry_run_test.go)
- [internal/server/finance_journal_voucher_role_test.go](../../internal/server/finance_journal_voucher_role_test.go)
- [internal/server/frontend_accessibility_test.go](../../internal/server/frontend_accessibility_test.go)
- [internal/server/generated_authz_test.go](../../internal/server/generated_authz_test.go)
- [internal/server/generated_cases_test.go](../../internal/server/generated_cases_test.go)
- [internal/server/generic_save_merge_test.go](../../internal/server/generic_save_merge_test.go)
- [internal/server/goods_before_po_stage148_38_test.go](../../internal/server/goods_before_po_stage148_38_test.go)
- [internal/server/grn_create_over_existing_test.go](../../internal/server/grn_create_over_existing_test.go)
- [internal/server/grn_steps_store_scope_test.go](../../internal/server/grn_steps_store_scope_test.go)
- [internal/server/gst_controls_generic_save_test.go](../../internal/server/gst_controls_generic_save_test.go)
- [internal/server/gst_controls_scale_test.go](../../internal/server/gst_controls_scale_test.go)
- [internal/server/guide_enhancement_test.go](../../internal/server/guide_enhancement_test.go)
- [internal/server/handlers_addons_test.go](../../internal/server/handlers_addons_test.go)
- [internal/server/handlers_approval_impact_test.go](../../internal/server/handlers_approval_impact_test.go)
- [internal/server/handlers_asset_count_test.go](../../internal/server/handlers_asset_count_test.go)
- [internal/server/handlers_asset_tags_test.go](../../internal/server/handlers_asset_tags_test.go)
- [internal/server/handlers_browser_errors_test.go](../../internal/server/handlers_browser_errors_test.go)
- [internal/server/handlers_core_list_filter_test.go](../../internal/server/handlers_core_list_filter_test.go)
- [internal/server/handlers_core_list_not_filter_test.go](../../internal/server/handlers_core_list_not_filter_test.go)
- [internal/server/handlers_core_list_search_test.go](../../internal/server/handlers_core_list_search_test.go)
- [internal/server/handlers_courier_test.go](../../internal/server/handlers_courier_test.go)
- [internal/server/handlers_csp_test.go](../../internal/server/handlers_csp_test.go)
- [internal/server/handlers_data_healer_test.go](../../internal/server/handlers_data_healer_test.go)
- [internal/server/handlers_doc_unusual_answer_test.go](../../internal/server/handlers_doc_unusual_answer_test.go)
- [internal/server/handlers_doc_unusual_test.go](../../internal/server/handlers_doc_unusual_test.go)
- [internal/server/handlers_environment_sandbox_test.go](../../internal/server/handlers_environment_sandbox_test.go)
- [internal/server/handlers_golive_test.go](../../internal/server/handlers_golive_test.go)
- [internal/server/handlers_guide_test.go](../../internal/server/handlers_guide_test.go)
- [internal/server/handlers_hr_day_test.go](../../internal/server/handlers_hr_day_test.go)
- [internal/server/handlers_import_migration_history_test.go](../../internal/server/handlers_import_migration_history_test.go)
- [internal/server/handlers_import_migration_test.go](../../internal/server/handlers_import_migration_test.go)
- [internal/server/handlers_import_staging_test.go](../../internal/server/handlers_import_staging_test.go)
- [internal/server/handlers_item_search_test.go](../../internal/server/handlers_item_search_test.go)
- [internal/server/handlers_ops_status_test.go](../../internal/server/handlers_ops_status_test.go)
- [internal/server/handlers_pim_ai_photos_test.go](../../internal/server/handlers_pim_ai_photos_test.go)
- [internal/server/handlers_pim_markdown_aged_test.go](../../internal/server/handlers_pim_markdown_aged_test.go)
- [internal/server/handlers_pos_bill_copy_test.go](../../internal/server/handlers_pos_bill_copy_test.go)
- [internal/server/handlers_pos_bought_together_test.go](../../internal/server/handlers_pos_bought_together_test.go)
- [internal/server/handlers_print_agent_test.go](../../internal/server/handlers_print_agent_test.go)
- [internal/server/handlers_public_media_test.go](../../internal/server/handlers_public_media_test.go)
- [internal/server/handlers_saas_billing_test.go](../../internal/server/handlers_saas_billing_test.go)
- [internal/server/handlers_security_notify_test.go](../../internal/server/handlers_security_notify_test.go)
- [internal/server/handlers_setup_path_test.go](../../internal/server/handlers_setup_path_test.go)
- [internal/server/handlers_vendor_bill_group_test.go](../../internal/server/handlers_vendor_bill_group_test.go)
- [internal/server/headers_test.go](../../internal/server/headers_test.go)
- [internal/server/hr_journeys_test.go](../../internal/server/hr_journeys_test.go)
- [internal/server/idempotency_audit_test.go](../../internal/server/idempotency_audit_test.go)
- [internal/server/import_dictionary_test.go](../../internal/server/import_dictionary_test.go)
- [internal/server/industry_lock_test.go](../../internal/server/industry_lock_test.go)
- [internal/server/inline_style_ratchet_test.go](../../internal/server/inline_style_ratchet_test.go)
- [internal/server/input_boundary_test.go](../../internal/server/input_boundary_test.go)
- [internal/server/insider_test.go](../../internal/server/insider_test.go)
- [internal/server/inventory_material_issue_access_test.go](../../internal/server/inventory_material_issue_access_test.go)
- [internal/server/inventory_stock_test.go](../../internal/server/inventory_stock_test.go)
- [internal/server/location_scope_test.go](../../internal/server/location_scope_test.go)
- [internal/server/locked_record_test.go](../../internal/server/locked_record_test.go)
- [internal/server/login_abuse_test.go](../../internal/server/login_abuse_test.go)
- [internal/server/manufacturing_confirm_replay_test.go](../../internal/server/manufacturing_confirm_replay_test.go)
- [internal/server/manufacturing_posting_access_test.go](../../internal/server/manufacturing_posting_access_test.go)
- [internal/server/method_not_allowed_test.go](../../internal/server/method_not_allowed_test.go)
- [internal/server/mfa_recovery_test.go](../../internal/server/mfa_recovery_test.go)
- [internal/server/mfa_tiers_test.go](../../internal/server/mfa_tiers_test.go)
- [internal/server/mfa_turn_off_test.go](../../internal/server/mfa_turn_off_test.go)
- [internal/server/middleware_app_build_test.go](../../internal/server/middleware_app_build_test.go)
- [internal/server/middleware_public_api_panic_test.go](../../internal/server/middleware_public_api_panic_test.go)
- [internal/server/module_manifest_test.go](../../internal/server/module_manifest_test.go)
- [internal/server/moving_cost_bill_cancel_test.go](../../internal/server/moving_cost_bill_cancel_test.go)
- [internal/server/oauth_token_test.go](../../internal/server/oauth_token_test.go)
- [internal/server/offer_pause_test.go](../../internal/server/offer_pause_test.go)
- [internal/server/oms_pick_queue_store_test.go](../../internal/server/oms_pick_queue_store_test.go)
- [internal/server/package_selection_test.go](../../internal/server/package_selection_test.go)
- [internal/server/page_inventory_test.go](../../internal/server/page_inventory_test.go)
- [internal/server/pim_dashboard_test.go](../../internal/server/pim_dashboard_test.go)
- [internal/server/pim_feed_export_test.go](../../internal/server/pim_feed_export_test.go)
- [internal/server/platform_billing_routes_test.go](../../internal/server/platform_billing_routes_test.go)
- [internal/server/platform_lockdown_test.go](../../internal/server/platform_lockdown_test.go)
- [internal/server/platform_support_test.go](../../internal/server/platform_support_test.go)
- [internal/server/po_delete_test.go](../../internal/server/po_delete_test.go)
- [internal/server/po_design_agreement_test.go](../../internal/server/po_design_agreement_test.go)
- [internal/server/po_preview_addresses_test.go](../../internal/server/po_preview_addresses_test.go)
- [internal/server/po_store_entity_stage148_48_test.go](../../internal/server/po_store_entity_stage148_48_test.go)
- [internal/server/pool_exhaustion_49105_test.go](../../internal/server/pool_exhaustion_49105_test.go)
- [internal/server/pos_atomic_checkout_test.go](../../internal/server/pos_atomic_checkout_test.go)
- [internal/server/pos_bill_remarks_test.go](../../internal/server/pos_bill_remarks_test.go)
- [internal/server/pos_bulk_bills_test.go](../../internal/server/pos_bulk_bills_test.go)
- [internal/server/pos_cash_movement_replay_test.go](../../internal/server/pos_cash_movement_replay_test.go)
- [internal/server/pos_offline_sales_held_test.go](../../internal/server/pos_offline_sales_held_test.go)
- [internal/server/pos_offline_sales_validated_test.go](../../internal/server/pos_offline_sales_validated_test.go)
- [internal/server/pos_pricing_test.go](../../internal/server/pos_pricing_test.go)
- [internal/server/pos_second_payment_test.go](../../internal/server/pos_second_payment_test.go)
- [internal/server/pos_store_profile_test.go](../../internal/server/pos_store_profile_test.go)
- [internal/server/printer_choice_test.go](../../internal/server/printer_choice_test.go)
- [internal/server/privileged_sessions_test.go](../../internal/server/privileged_sessions_test.go)
- [internal/server/procurement_handler_gates_test.go](../../internal/server/procurement_handler_gates_test.go)
- [internal/server/product_sheet_fixa_test.go](../../internal/server/product_sheet_fixa_test.go)
- [internal/server/purchase_requisition_catalog_test.go](../../internal/server/purchase_requisition_catalog_test.go)
- [internal/server/purchase_trust_access_test.go](../../internal/server/purchase_trust_access_test.go)
- [internal/server/quality_stock_age_off_test.go](../../internal/server/quality_stock_age_off_test.go)
- [internal/server/rate_limit_bounds_test.go](../../internal/server/rate_limit_bounds_test.go)
- [internal/server/ratelimit_csp_test.go](../../internal/server/ratelimit_csp_test.go)
- [internal/server/ratelimit_test.go](../../internal/server/ratelimit_test.go)
- [internal/server/redteam_authz_test.go](../../internal/server/redteam_authz_test.go)
- [internal/server/redteam_helpers_shared_test.go](../../internal/server/redteam_helpers_shared_test.go)
- [internal/server/redteam_helpers_test.go](../../internal/server/redteam_helpers_test.go)
- [internal/server/redteam_price_tamper_test.go](../../internal/server/redteam_price_tamper_test.go)
- [internal/server/refusal_hint_test.go](../../internal/server/refusal_hint_test.go)
- [internal/server/refused_steps_test.go](../../internal/server/refused_steps_test.go)
- [internal/server/regression_test.go](../../internal/server/regression_test.go)
- [internal/server/remember_device_test.go](../../internal/server/remember_device_test.go)
- [internal/server/report_contract_test.go](../../internal/server/report_contract_test.go)
- [internal/server/report_old_endpoints_store_cut_test.go](../../internal/server/report_old_endpoints_store_cut_test.go)
- [internal/server/report_paging_test.go](../../internal/server/report_paging_test.go)
- [internal/server/report_schedule_form_test.go](../../internal/server/report_schedule_form_test.go)
- [internal/server/report_schedule_owner_test.go](../../internal/server/report_schedule_owner_test.go)
- [internal/server/request_envelope_test.go](../../internal/server/request_envelope_test.go)
- [internal/server/resource_exhaustion_49105_test.go](../../internal/server/resource_exhaustion_49105_test.go)
- [internal/server/response_etag_test.go](../../internal/server/response_etag_test.go)
- [internal/server/returns_test.go](../../internal/server/returns_test.go)
- [internal/server/rf_probes_test.go](../../internal/server/rf_probes_test.go)
- [internal/server/role_change_test.go](../../internal/server/role_change_test.go)
- [internal/server/route_capabilities_test.go](../../internal/server/route_capabilities_test.go)
- [internal/server/route_permissions_test.go](../../internal/server/route_permissions_test.go)
- [internal/server/safe_overrides_test.go](../../internal/server/safe_overrides_test.go)
- [internal/server/sales_incentives_test.go](../../internal/server/sales_incentives_test.go)
- [internal/server/screen_burst_test.go](../../internal/server/screen_burst_test.go)
- [internal/server/search_consistency_test.go](../../internal/server/search_consistency_test.go)
- [internal/server/search_identity_design_combination_test.go](../../internal/server/search_identity_design_combination_test.go)
- [internal/server/search_identity_scope_test.go](../../internal/server/search_identity_scope_test.go)
- [internal/server/search_item_design_number_test.go](../../internal/server/search_item_design_number_test.go)
- [internal/server/security_automation_key_test.go](../../internal/server/security_automation_key_test.go)
- [internal/server/security_cost_test.go](../../internal/server/security_cost_test.go)
- [internal/server/security_ops_test.go](../../internal/server/security_ops_test.go)
- [internal/server/security_privacy_approver_test.go](../../internal/server/security_privacy_approver_test.go)
- [internal/server/security_read_only_test.go](../../internal/server/security_read_only_test.go)
- [internal/server/security_rest_test.go](../../internal/server/security_rest_test.go)
- [internal/server/self_scope_decision_test.go](../../internal/server/self_scope_decision_test.go)
- [internal/server/self_scope_write_test.go](../../internal/server/self_scope_write_test.go)
- [internal/server/server_test.go](../../internal/server/server_test.go)
- [internal/server/session_revocation_test.go](../../internal/server/session_revocation_test.go)
- [internal/server/settings_update_validation_test.go](../../internal/server/settings_update_validation_test.go)
- [internal/server/setup_operator_test.go](../../internal/server/setup_operator_test.go)
- [internal/server/setup_workbook_bank_change_test.go](../../internal/server/setup_workbook_bank_change_test.go)
- [internal/server/setup_workbook_test.go](../../internal/server/setup_workbook_test.go)
- [internal/server/shared_ui_test.go](../../internal/server/shared_ui_test.go)
- [internal/server/shell_ui_contract_test.go](../../internal/server/shell_ui_contract_test.go)
- [internal/server/shipment_tracking_refusal_test.go](../../internal/server/shipment_tracking_refusal_test.go)
- [internal/server/shortcuts_test.go](../../internal/server/shortcuts_test.go)
- [internal/server/sign_in_address_test.go](../../internal/server/sign_in_address_test.go)
- [internal/server/sign_in_test.go](../../internal/server/sign_in_test.go)
- [internal/server/soft_delete_test.go](../../internal/server/soft_delete_test.go)
- [internal/server/static_fileserver_test.go](../../internal/server/static_fileserver_test.go)
- [internal/server/stewardship_door_test.go](../../internal/server/stewardship_door_test.go)
- [internal/server/store_app_pin_session_test.go](../../internal/server/store_app_pin_session_test.go)
- [internal/server/store_app_test.go](../../internal/server/store_app_test.go)
- [internal/server/supplier_portal_orders_test.go](../../internal/server/supplier_portal_orders_test.go)
- [internal/server/supplier_portal_test.go](../../internal/server/supplier_portal_test.go)
- [internal/server/supply_state_bom_variance_test.go](../../internal/server/supply_state_bom_variance_test.go)
- [internal/server/system_faults_test.go](../../internal/server/system_faults_test.go)
- [internal/server/task_tracking_test.go](../../internal/server/task_tracking_test.go)
- [internal/server/tenant_harness_test.go](../../internal/server/tenant_harness_test.go)
- [internal/server/tenant_host_test.go](../../internal/server/tenant_host_test.go)
- [internal/server/tenant_matrix_test.go](../../internal/server/tenant_matrix_test.go)
- [internal/server/tenant_test.go](../../internal/server/tenant_test.go)
- [internal/server/testdb_test.go](../../internal/server/testdb_test.go)
- [internal/server/timing_test.go](../../internal/server/timing_test.go)
- [internal/server/ui_type_scale_test.go](../../internal/server/ui_type_scale_test.go)
- [internal/server/unknown_client_test.go](../../internal/server/unknown_client_test.go)
- [internal/server/user_move_store_test.go](../../internal/server/user_move_store_test.go)
- [internal/server/user_shortcut_roles_test.go](../../internal/server/user_shortcut_roles_test.go)
- [internal/server/user_unlock_test.go](../../internal/server/user_unlock_test.go)
- [internal/server/vendor_change_access_test.go](../../internal/server/vendor_change_access_test.go)
- [internal/server/vendor_money_docs_test.go](../../internal/server/vendor_money_docs_test.go)
- [internal/server/version_release_test.go](../../internal/server/version_release_test.go)
- [internal/server/webhook_redelivery_test.go](../../internal/server/webhook_redelivery_test.go)
- [internal/server/wms_store_scope_test.go](../../internal/server/wms_store_scope_test.go)
- [internal/server/workbook_error_csv_test.go](../../internal/server/workbook_error_csv_test.go)
- [internal/sftp/sftp_test.go](../../internal/sftp/sftp_test.go)
- [internal/supplychain/gate_test.go](../../internal/supplychain/gate_test.go)
- [internal/supplychain/ledger_test.go](../../internal/supplychain/ledger_test.go)
- [internal/supplychain/manifest_test.go](../../internal/supplychain/manifest_test.go)
- [internal/supplychain/vendored_test.go](../../internal/supplychain/vendored_test.go)
- [internal/testfault/testfault.go](../../internal/testfault/testfault.go)
- [internal/webasset/comment_strip_test.go](../../internal/webasset/comment_strip_test.go)
- [internal/webasset/css_tokens_test.go](../../internal/webasset/css_tokens_test.go)
- [internal/webasset/guide_atlas_test.go](../../internal/webasset/guide_atlas_test.go)
- [internal/webasset/guide_called_test.go](../../internal/webasset/guide_called_test.go)
- [internal/webasset/guide_tours_test.go](../../internal/webasset/guide_tours_test.go)
- [internal/webasset/row_buttons_test.go](../../internal/webasset/row_buttons_test.go)
- [internal/webasset/served_files_test.go](../../internal/webasset/served_files_test.go)
- [internal/webasset/shared_helper_imports_test.go](../../internal/webasset/shared_helper_imports_test.go)
- [internal/webasset/window_calls_test.go](../../internal/webasset/window_calls_test.go)

</details>

## 6. What the brain does not know yet

Nothing — every one of the 4187 files in the working tree is claimed by a region (100.0% coverage). When that stops being true, the unclaimed files get listed here and `update-brain.ps1 -Check` fails, which is the signal to add a `match` pattern (or a whole new region) to `brain.map.json`.

Two other things the brain is honest about not seeing:

- **3264 of 4187 files are parsed into the call graph.** The rest — `.sql` migrations, JSON industry profiles, PowerShell, CI config, Markdown — are filed into regions by path, but contribute no symbols or edges, because graphify has no extractor for them. A region can therefore be substantial and still show few symbols.
- **3038 graph nodes are external type references** (`sql.Tx`, `context.Context` and friends) with no source file of their own. They belong to no region by design.

