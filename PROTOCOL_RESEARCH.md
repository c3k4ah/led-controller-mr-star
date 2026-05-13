# Documentation de Recherche : Protocole Bluetooth LED "MR Star"

Ce document récapitule le processus de recherche, les fausses pistes et la découverte finale du protocole utilisé par les contrôleurs LED de l'application **MR Star**.

## 1. Contexte Initial
L'objectif était de piloter un ruban LED Bluetooth (MAC: `80:AC:C8:68:E7:34`, Nom: `GATT--DEMO`) dont le protocole était inconnu. Le code original tentait d'envoyer des octets RGB bruts `[R, G, B]`, ce qui ne produisait aucun résultat.

## 2. Processus de Découverte

### Phase 1 : Scan des Protocoles Communs
Nous avons testé les protocoles les plus répandus (HiLighting, Triones, ELK-BLEDOM, etc.) sans succès. L'appareil restait inerte.

### Phase 2 : Exploration du Format ASCII/JSON
Une réaction a été observée lors de l'envoi de chaînes JSON (ex: `{"r":255,...}`). L'appareil se mettait à **clignoter en blanc**, mais :
- Il ignorait les valeurs de couleurs.
- Il s'éteignait après 5 secondes d'inactivité.
- Le clignotement blanc semblait être un signal d'erreur ("Commande reçue mais malformée").

### Phase 3 : Identification du Fabricant
L'utilisateur a identifié l'application officielle : **MR Star**. Des recherches approfondies ont lié cette application à la société **FINDN LTD** (Lenze Technology).

### Phase 4 : Analyse du Protocole FINDN / MR Star
Grâce à l'analyse de projets open-source existants (notamment pour l'intégration Home Assistant), nous avons découvert que le protocole est **binaire** et non JSON. 

**Particularités :**
- Utilisation de la Teinte (Hue) et Saturation (Saturation) au lieu du RGB direct.
- Nécessité d'une commande d'allumage spécifique pour empêcher la mise en veille automatique après 5 secondes.

## 3. Spécifications Techniques Finales

### Initialisation (Handshake)
Dès la connexion, il est impératif d'envoyer la commande Power ON :
`BC 01 01 01 55` (Hexadécimal)

### Modification de la Couleur (HS)
Format : `BC 04 06 [H1] [H2] [S1] [S2] 00 00 55`
- **H** : 0-360 (Teinte)
- **S** : 0-1000 (Saturation)

### Luminosité
Format : `BC 05 06 [B1] [B2] 00 00 00 00 55`
- **B** : 0-1000 (Luminosité)

## 4. Résultats
L'intégration dans `main.py` a permis de :
1. Allumer la LED de manière stable.
2. Piloter la roue chromatique avec une précision parfaite.
3. Supprimer les instabilités de connexion.

---
*Note : Cette documentation permet désormais de porter le pilotage de ces LEDs sur n'importe quel langage (Flutter, Go, C#, etc.) en utilisant les trames binaires détaillées ci-dessus.*
