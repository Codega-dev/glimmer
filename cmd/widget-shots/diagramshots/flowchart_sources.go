package diagramshots

// Sources of the flowchart shots: diagrams copied byte for byte from
// diagram/mermaid/testdata/corpus/wiki, which is anonymised, so this public
// repository holds no consumer concepts. TestShotSources_MatchCorpus pins each
// against its file.
const (
	srcPipeline = `flowchart TD
    B(Oudi)
    B -->C(Je minugive)
    C -->D(PM Pewara)
    D -->E(Zomuw jiwikem)
    E -->F(Vomag sizadov)
    F -->A(Fejanisi - tafogihokon)
    E -->C 
    D -->C 
    B-->H(Fejanisi - hif't jutipukiv)
    B-->I(Fejanisi - melahahiw)
    B-->J(Fejanisi - zu jemofu)
`
	srcGroups = `flowchart
    subgraph P["Sakuku Fezitu Pola"]
        i1[Koteteni 1 zarofa] --> Wevaj --> Ligahor --> Fezitu --> Wevaj -.-> c
        c([Mozaz/Tunahureb]) --> i2[Koteteni 2 zarofa] --> r[Favira vowa dolu oavala] --> Wevaj
    end
`
	srcNested = `%%{init: { 'logLevel': 'debug', 'theme': 'dark', 'startOnLoad': true, 'securityLevel': 'loose' } }%%
flowchart TD
    subgraph Fubekozim
        subgraph Wutipovima
            Dukilipafajek[Dukilipafajek] -. danole .-> _Sozumulahanowolawe[\Juz zo kupe oijo Bakajaf Bomepat/]
        end

            _Sozumulahanowolawe == Kab pek sobane oijo bakajaf bomepat ==> _Maropobapiwemunelap[\Vanewusu fis/]
        subgraph Morikeh
            Tuzod[Tuzod] -. danole .-> _Maropobapiwemunelap[\Vanewusu mesofela fis/]
            _Maropobapiwemunelap --lupi lub bakajaf vowa bomepat--> gazilenukaj[gazilenukaj]
            gazilenukaj --lemakijivirusanu--> _Popagobidas{{Sibep hidabi zo num?}}
            _Popagobidas{{Sibep hidabi zo num?}} --lukonota gifuw ludu kab, vo daf hidabi --> Mupegoh

            subgraph Mupegoh
                bizovumev[bizovumev]
            end
            Mupegoh --> Pepasozejan

            subgraph Pepasozejan
                Pepasozejan.Galuf[Pepasozejan.Galuf]
            end
            Pepasozejan -->Fuvebige

            subgraph Fuvebige
                jifivukapehig[Nusek Dogi Ludu]
            end
            Fuvebige --> Vefinoka

            subgraph Vefinoka
                dupofefoli[dupofefoli]
            end
            Vefinoka --> Hizuremame

            subgraph Hizuremame
                Jiveve[Jiveve]
            end
        end
    end

    click dupofefoli href ".#section-6" "Zef Hupi Ludu Buvovez" _self
    click Dukilipafajek href ".#section-7" "Zef Wutipovima buvovez" _self
    click Jiveve href ".#section-8" "Zef Jiveve Buvovez" _self
    click jifivukapehig href ".#section-9" "Zef Dogi Ludu Buvovez" _self
    click Pepasozejan.Galuf href ".#section-10" "Zef Jil Ludu Luva Buvovez" _self
    click bizovumev href ".#section-11" "Zef Mupegoh Buvovez" _self

    classDef clickable fill:blue,stroke:#333,stroke-width:4px;

`
	srcLinks = `%%{init: { 'logLevel': 'debug', 'theme': 'dark', 'startOnLoad': true, 'securityLevel': 'loose' } }%%
flowchart TD
    subgraph Kivosefop
        gir.Behiwubareki-->gir.sojatavudigakizapup
        wi.Behiwubareki
        end
    subgraph Riserinirofelozeka
        _Hiwemupuzababedi{{Jale gih kogimud \n vihav lipusaz?}}--zeb-->wi.Behiwubareki
        _Hiwemupuzababedi--wo-->Nuhapebavivorunakap
        Nuhapebavivorunakap-.danole.->vasujujojisajekesimogojovemase
        Nuhapebavivorunakap-.danole.->wi.japabitepawufom
        end
    gir.sojatavudigakizapup-->_Hiwemupuzababedi
    Nuhapebavivorunakap-->wi.Behiwubareki

    subgraph kudanafomu
        newe(Ho Fe)
        end

    click gir.Behiwubareki ".#section-4" "Ho kigi zo kivosefop" _self
    click wi.Behiwubareki ".#section-4" "Ho kigi zo kivosefop" _self
    click vasujujojisajekesimogojovemase ".#section-5" "Zef danole" _self
    click newe href ".#section-4" "Ho kigi zo kivosefop" _self

    classDef clickable fill:blue,stroke:#333,stroke-width:4px;
`
	srcState = `stateDiagram-v2
    Direction LR
    [*] --> Bome
    State "Wo Ludu Lahezad" as Kopobu {
        Bidu_kopobu : Bidu (wo ludu)
        Bome --> Bidu_kopobu
        HU_Wusedu : HU Wusedu
        Bidu_kopobu --> HU_Wusedu
        HU_Wusedu --> Bakare
        Bidu_kopobu --> Vifemod
        Vifemod --> Bidu_kopobu
        Vifemod --> Zupurere
    }
    Vifemod --> Ouhuleji
    Ouhuleji --> Bidu_ludu
    state "Ludu Lahezad" as Ludu {
        Bidu_ludu : Bidu (ludu)
        Bidu_ludu --> Nazudiru
        Nazudiru --> Bidu_ludu
        Bidu_ludu --> Fese
        Fese --> Bidu_ludu
        Fese --> Nazudiru
    }
    Bidu_ludu --> Vifemod
`
)
