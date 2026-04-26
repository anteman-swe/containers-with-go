# Container and OS Image Experiment
#### A small-scale experiment building a Docker-like container engine in Go, along with a custom minimal Linux system image.

This project was built following an inspiring talk by Liz Rice. I have since modernized the implementation to ensure full compatibility with cgroups v2.  

Getting Started

- Build the project: Compile the Go source file using:
```bash
    go build -o mycontainer main.go
```
- Run the container:  
On a Linux machine, you can launch the container with the following command:
```bash

    sudo ./mycontainer run anteman-linux-image bash
```
Note: *You can rename "mycontainer" to whatever you prefer.*

How it works: 

- The Shell: In this example, bash is the shell running inside the image. If you build an image featuring a different binary or shell, simply replace bash with that program's name.

- Image: My Linux image is bundled as a .tar.gz archive. The container engine handles the extraction process. You can use your own custom images as long as they are compressed in the .tar.gz format (ensure you provide the name without the file extension in the command and the filename).

Reflections

This has been a rewarding experiment, providing deep insights into the inner workings of both *containers* and *Linux internals*.

---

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
