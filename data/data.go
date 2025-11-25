package data

func GetProfile() Profile {
	return Profile{
		Name:  "이기상",
		Title: "DevOps Engineer",
		Contact: Contact{
			Phone:  "010-6483-6644",
			Email:  "dudegs.py@gmail.com",
			Blog:   "https://velog.io/@masterkorea01/posts",
			Notion: "https://upbeat-suede-20b.notion.site/2265782662ce8071aeb7f67163e63467?pvs=74",
		},
		Education: []Education{
			{
				Institution: "방송통신대학교 대학원",
				Degree:      "정보과학과 석사",
				Period:      "2023.09 - 재학 중",
				Description: "클라우드, 암호학, ML, Deep Learning 등",
			},
			{
				Institution: "동국대학교 DUICA",
				Degree:      "컴퓨터공학 학사",
				Period:      "2020.03 - 2022.02",
				Description: "운영체제, 네트워크, 자료구조 등 CS 기초 심화 학습",
			},
		},
		Certifications: []Certification{
			{
				Name:   "CKAD (Certified Kubernetes Application Developer)",
				Issuer: "CNCF",
				Date:   "2024.02",
			},
			{
				Name:   "AWS Certified DevOps Engineer - Professional",
				Issuer: "AWS",
				Date:   "2023.07",
			},
			{
				Name:   "AWS Certified Developer - Associate",
				Issuer: "AWS",
				Date:   "2023.02",
			},
			{
				Name:   "AWS Certified Cloud Practional",
				Issuer: "AWS",
				Date:   "2022.12",
			},
		},
		Experience: []Experience{
			{
				Company: "제노솔루션(XenoSolution)",
				Role:    "DevOps Engineer",
				Period:  "2025.09 - 현재",
				Description: []string{
					"K8s GPU 서버 운영 및 유지보수",
				},
			},
			{
				Company: "한국공교육원",
				Role:    "Devops Engineer",
				Period:  "2024.11 - 2025.09",
				Description: []string{
					"민방위 사이버 교육, 민방위 전차출결 등 시스템 안정성 확보",
					"CICD 구축, 운영 및 유지보수, 빌드 최적화",
					"서비스 및 인프라 보안 구축 및 운영",
					"스트레스 테스트를 통한 인프라 비용 및 서버 내구성 검증",
					"클라우드 인프라 관리",
					"클라우드 인프라 비용 관리",
					"CSAP 인증 유지",
					"모니터링, 로깅 시스템 구축 및 운영",
					"자동화 알림 시스템 구축 및 운영",
					"백업 및 모니터링 증적 보고 자동화",
					"정보보호위원회 소속 정보보호 담당자 업무 진행",
				},
			},
			{
				Company: "자이온(Xion)",
				Role:    "Devops Engineer & Backend Developer",
				Period:  "2024.01 - 2024.11",
				Description: []string{
					"백엔드 API 개발",
					"데이터베이스 설계",
					"데이터베이스 마이그레이션",
					"Airflow + Kakfa의 주기적 스케쥴링 데이터 파이프라인 개발",
					"폐쇄망 환경에서 K8s 클러스터 구축",
					"Argocd, Jenkins 등 다양한 CICD 시스템 구축",
				},
			},
			{
				Company: "똑똑한 개발자",
				Role:    "Backend Developer",
				Period:  "2022.09 - 2023.12",
				Description: []string{
					"고객사 백엔드 API 개발 및 유지보수",
					"데이터베이스 설계",
					"데이터베이스 마이그레이션",
					"AWS 환경에서의 서버리스 인프라 구축 및 개선",
					"Github Action + CloudFormation (IaC)를 결합한 파이프라인 개선",
					"자체 사내 ECS 모니터링 구축",
				},
			},
			{
				Company: "모블디",
				Role:    "Backend Developer",
				Period:  "2021.12 - 2022.08",
				Description: []string{
					"백엔드 API 개발",
					"데이터베이스 설계",
					"데이터베이스 마이그레이션",
					"인스타그램 크롤링 시스템 개발",
				},
			},
		},
		Projects: []Project{
			{
				Company: "제노솔루션",
				Name:    "[W사] K8s GPU 서버(vLLM) 클러스터 운영 및 유지보수",
				Role:    "인프라 담당",
				Description: []string{
					"CICD 파이프라인 구성",
					"K8s 클러스터 운영",
				},
				TechStack: []string{"On-Premise", "Kubernetes", "Gitlab", "ArgoCD", "MIG"},
			},
			{
				Company: "제노솔루션",
				Name:    "[H사] K8s 클러스터 운영 및 유지보수",
				Role:    "인프라 담당",
				Description: []string{
					"클러스터 유지보수",
					"시스템 가용성 테스트",
				},
				TechStack: []string{"On-Premise", "Kubernetes", "Gitlab", "ArgoCD", "MIG"},
			},
			{
				Company: "한국공교육원",
				Name:    "클라우드 인프라 운영 비용 효율화",
				Role:    "Devops Engineer",
				Description: []string{
					"매월 발생되는 비용을 문서화하여 검토해서\n  불필요하게 지불되는 리소스가 있는지 분석.",
					"전년도 동일월 대비 50% 비용 절감.",
				},
				TechStack: []string{"ELK", "Filebeat"},
			},
			{
				Company: "한국공교육원",
				Name:    "CSAP 인증 유지",
				Role:    "정보보호 담당자",
				Description: []string{
					"CSAP 인증 유지 및 백업",
					"모니터링 시스템 개선",
					"임직원 PC 자가점검 진행",
				},
				TechStack: []string{"NaverCloud", "Linux"},
			},
			{
				Company: "한국공교육원",
				Name:    "ELK 스택을 활용한 로깅 중앙관리 도입 및 운영",
				Role:    "Devops Engineer",
				Description: []string{
					"ELK 시스템 구축 및 운영",
				},
				TechStack: []string{"ELK", "Filebeat"},
			},
			{
				Company: "한국공교육원",
				Name:    "Elasticsearch 인덱스 Snapshot 백업 및 복원 자동화",
				Role:    "Devops Engineer",
				Description: []string{
					"ES 백업 자동화",
				},
				TechStack: []string{"ELK", "Linux"},
			},
			{
				Company: "한국공교육원",
				Name:    "서버 내구성, 가용성 검증",
				Role:    "Devops Engineer",
				Description: []string{
					"Jmeter 스트레스 테스트",
					"서버 내구성, 가용성 검증",
				},
				TechStack: []string{"Jmeter"},
			},
			{
				Company: "한국공교육원",
				Name:    "프로세스 및 OS 상태 확인 시스템 도입 및 운영",
				Role:    "Devops Engineer",
				Description: []string{
					"시스템 운영 자동화",
				},
				TechStack: []string{"Linux"},
			},
			{
				Company: "한국공교육원",
				Name:    "민방위 사이버교육 V2 (로그 파이프라인 개선)",
				Role:    "Devops Engineer",
				Description: []string{
					"이벤트 기반 로깅 개선",
				},
				TechStack: []string{"ELK", "Kafka"},
			},
			{
				Company: "자이온(Xion)",
				Name:    "PMA - 다양한 IT 자산 관리 및 유지보수, 점검 자동화 솔루션",
				Role:    "Devops Engineer",
				Description: []string{
					"백엔드 API 개발",
					"Airflow,Kakfa 데이터 시스템 구축",
					"K8s 클러스터 구축(폐쇄망)",
					"CICD 시스템 구축",
				},
				TechStack: []string{"ELK", "Kafka"},
			},
		},
		Skills: []Skill{
			{Category: "Languages", Items: []string{"Python", "Bash"}},
			{Category: "Cloud & Infrastructure", Items: []string{"AWS", "NCP", "Terraform", "Ansible"}},
			{Category: "Container & Orchestration", Items: []string{"Docker", "Kubernetes"}},
			{Category: "CI/CD", Items: []string{"Jenkins", "GitLab Runner", "Github Actions", "ArgoCD"}},
			{Category: "Monitoring", Items: []string{"Prometheus", "Grafana", "ELK Stack"}},
		},
		ImpressiveExperiences: []ImpressiveExperience{
			{
				Title:       "(주)한국공교육원 - 오토스케일링 도입을 하지 않은 것에 대하여",
				Situation:   "민방위, 예비군 서비스의 사용자 트래픽을 감당하기 위하여 인프라 규모를 정의해야 했다.\nJmeter로 스트레스 테스트를 약 2주간 진행하고 전년도 데이터를 참고하여 추정하고 정의하였으나,\n서버의 경우 오토스케일링을 사용하지 않고 직접 대수를 지정해서 운영하기로 결정하였다",
				Reason:      "1. CPU, 메모리, 디스크 등 하드웨어 리소스의 특정 임계치를 넘으면 오토스케일링 정책이 수행되어 정책에 따라 서버가 증감되는데, CPU가 높다고 서비스가 불안정하다고 말할 수 없다.\n    nginx의 active user, api response time, LB의 concurrent user, DB rqps, wqps, slow query 등 여러 지표를 보고 서버를 증감시키고 싶었으나, 클라우드에서는 쉽지 않았다.\n\n2. 오토스케일링을 적용하게 되면 새로운 서버가 뜨고 LB TargetGroup에 등록되어 LB 헬스체크까지 이루어지는 데 시간이 오래 소요가 된다.\n    그렇게 되면 오토스케일링으로 생성된 서버들이 안정적으로 기존 구조에 붙는 것보다 사용자들이 유입되는 속도가 더 빠르다.",
				Solution:    "Jmeter 등 스트레스 테스트 툴로 충분한 테스트를 거치고, 실제 사용자 데이터를 기반으로 하여 인프라 규모를 예측하고 최대 동접자를 추정하여 서비스를 오픈하기 전에 미리 서버를 증설해놓고 시작.",
				Improvement: "서버를 수동으로 늘리고 줄이는 등 관리를 하는 것으로 결정했어도,\nIaC를 일찍 도입해서 코드로 인프라를 관리했다면 서버의 증설/축소가 훨씬 수월했을 것이다.",
			},
			{
				Title:       "똑똑한 개발자 - Pyler 프로젝트에서의 대용량 데이터 핸들링에 대하여",
				Situation:   "서버에서 많은 양의 데이터를 GCP Pubsub에 전달하고 SQS로 데이터 분석 결과를 받고 람다를 통해 가공하여 RDS에 적재한다.",
				Problem:     "서버에서 GCP로 pubsub에 데이터를 전달하는 과정 중 쿼리 수행량이 많았다.\nLambda에서 RDS로 적재하는 과정 중 데드락이 발생하였고 이로 인해 SQS 메세지를 람다가 수행하는 과정 중 메세지 유실이 발생하였다.",
				Solution:    "1) 필요한 데이터를 한 번에 조회하고 조회한 데이터를 일정한 크기로 분할하여\n    메모리단에서 배치 처리 후 GCP에 전달하도록 코드를 리팩토링했다.\n    커넥션 관리가 필요한 관계형 데이터베이스와 Lambda는 맞지 않음을 알게되었고 Nosql로 전환하기에는 시간이 없어서 람다에서 RDS 락 체크를 하였다.\n\n2) 먼저 지수백오프 전략으로 쿼리 재시도를 수행.\n\n3) 이 외에도 statement_timeout을 설정하여길게 걸리는 트랜잭션을 자동으로 중단하여 데드락을 피하도록 함.\n\n4) DLQ를 설정하여 재처리, SQS에 Visibility Timeout(메시지가 처리 중일 때 다른 컨슈머에게 보이지 않도록 하는 기간) 을 적절히 설정하여 동일한 메세지가 여러번 전송되는 현상을 방지 및 람다 함수 자체의 타임아웃을 길게 설정",
				Improvement: "서비스 특성과 Lambda의 내부 구조를 일찍 알았더라면, RDB가 아닌 DynamoDB 등과 같은 NoSQL을 선택했을 것이다.\n다음에 이와 같은 Pub/Sub 구조의 대용량 이벤트 데이터를 처리할 때가 온다면,\nLamda가 아니라 개별 서버를 구축하고 애플리케이션에서 처리할 수 있도록 구축해보고 싶다.",
			},
			{
				Title:       "자이온아이티에스 - On-Prem 환경에서의 K8s 로드밸런서 서비스",
				Situation:   "Ingress를 통해 서비스 트래픽 라우팅을 진행 중이었는데, 하나의 네트워크 Gateway로 트래픽을 받도록 해야한다.",
				Problem:     "Nginx Ingress Controller를 로드밸런서로 노출하여 External IP를 부여해야하는데 클라우드 환경이 아닌 On-Prem 환경에서 로드밸런서 타입의 서비스를 사용할 수 없었다.",
				Solution:    "Metal-LB를 Layer 2 모드로 설치하고 할당 가능한 IP 대역을 CIDR 32비트로 지정하여 사내 네트워크 게이트웨이 IP 하나를 지정. Nginx Ingress Controller의 SVC 타입을 LoadBalancer로 변경. 개발자 각 개인 노트북의 /etc/hosts내용을 사내 네트워크 게이트웨이 대역 한개와 도메인을 추가하여 반영",
				Improvement: "/etc/hosts를 변경하면서 반영하는 것이 아니라 Ingress를 SSL/TLS 세팅하여 하용하도록 내부 도메인 인증을 진행했으면 더 좋았을 것같다.",
			},
			{
				Title:     "자이온아이티에스 - On-Prem 환경에서의 dial tcp 192.168.3.225:6443: connect: connection refused",
				Situation: "워커노드들의 메모리 증설을 위해 VM을 shutdown 하고나서 재 실행 후 에러가 발생",
				Problem:   "kubectl 명령어가 실행되지 않고 6443 connection refused 에러가 발생했다. kube-apiserver, controller-manager, etcd가 주기적으로 죽었다가 실행됨",
				Trace:     "cri 호환 컨테이너 런타임 CLI로 노드 컨테이너 및 컨테이너 로그 확인.\nkube-apiserver와 etcd, kube-scheduler, controller-manager, etcd가 지속적으로 down됨.\n로그를 확인해 보니 kube-apiserver가 etcd와의 연결이 안되는 것을 확인.\nfailed to connect to {Addr: '127.0.0.1:2379', ServerName: '127.0.0.1', }.\ncrictl로 etcd 로그를 보니 포트가 이미 사용 중이라는 내용을 확인",
				Solution:  "포트 바인딩 확인 후 프로세스 종료 및 kubelet 재시작",
			},
		},
	}
}

func (p Profile) GetTotalExperience() string {
	// Simple calculation based on the first job
	// In a real app, you'd parse the dates.
	// First job is 2021.12
	return "4년"
}
