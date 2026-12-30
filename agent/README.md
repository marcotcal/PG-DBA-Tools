# PG DBA AGENT

## Preparation

First copy and put your data on config.yaml

'''
cp config.yaml.example config.yaml
'''

Log Files directory for your user. (test purpose)

'''
sudo mkdir -p /var/log/pgdbagent
sudo chown your_user:your_user /var/log/pgdbagent
sudo chmod 750 /var/log/pgdbagent
'''

Service file 

/etc/systemd/system/pgdbagent.service:

'''
ini
[Service]
User=pgdbagent
Group=pgdbagent
LogsDirectory=pgdbagent
LogsDirectoryMode=0750
'''