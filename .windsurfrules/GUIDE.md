# General
This Project aim PC metrics collectable to owner who need to take care of their asset. The feature only capable for two main function like schedule report and live report. Schedule report will be determined by how long interval time will be reported to users (sending data to server). Live report meaning we present the data to server in realtime.

# Code Style
This project use golang as main language with good code design pattern, leveraging widerange of golang projects. Prefer to use native golang library instead of using thirdparty. If necessary to use thirdparty you need to asking it first with project owner acceptance. 

# Storage
The PC metrics collection (Not my final name yet) will leverage sqlite as main storage, the metrics should be detailed information from the PC meaning no single piece information will lost. Create an algorithm when users need to get live data meaning we need to maintain among pc load information sending to the server and store the data in the mean time.
 