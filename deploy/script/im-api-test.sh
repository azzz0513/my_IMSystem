#!/bin/bash
reso_addr='registry.cn-hangzhou.aliyuncs.com/my-imsystem/im-api-dev'
tag='latest'

container_name="my-imsystem-im-api-test"

docker stop ${container_name}

docker rm ${container_name}

# docker rmi ${reso_addr}:${tag}

# docker pull ${reso_addr}:${tag}


# 如果需要指定配置文件的
docker run -p 8890:8890 --network my_imsystem_my-imsystem -e POD_IP=${pod_ip}  --name=${container_name} -d ${reso_addr}:${tag}