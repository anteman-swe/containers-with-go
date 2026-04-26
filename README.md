# Experiment med Container och system-avbild
#### Ett litet experiment med att bygga en egen container liknande Docker i Go och en avbild med ett minimalt linux-system som jag också byggt själv

Jag har byggt min container efter att ha tittat på ett föredrag av ***Liz Rice*** och därefter moderniserat hennes version till att fungera med cgroups v2

- Jag har kompilerat go-filen med: 
```bash
go build -o mycontainer main.go
```
- På en *Linux-dator* kan man sedan köra containern med kommandot:
```bash
sudo ./mycontainer run anteman-linux-image bash
```
Namnet *mycontainer* är helt valbart till vad du vill.

`bash`är den terminal/skal som jag kör i min avbild, om man gör en egen avbild med något annat program så använder man det namnet... 

Min linux-avbild är paketerad som en `.tar.gz` och packas upp i min container så om man vill kan man använda sin egen avbild så länge den är paketerad som en `.tar.gz` utan filändelsen `.tar.gz`

Det här har varit ett roligt litet experiment och jag har lärt mig mycket om hur både *containrar* och *Linux* fungerar.
